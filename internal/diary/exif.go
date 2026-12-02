package diary

import (
	"bytes"
	"encoding/binary"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"strings"
	"time"
)

// ExtractImageInfo 从本地图片字节中读取尺寸与轻量 EXIF/GPS 元数据。
// 支持 JPEG (APP1 Exif) 与 PNG (eXIf chunk)；无 EXIF 或非支持格式安静返回 nil，不阻塞保存。
func ExtractImageInfo(data []byte) (width *int, height *int, metadata *PhotoMetadata) {
	if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil && cfg.Width > 0 && cfg.Height > 0 {
		w, h := cfg.Width, cfg.Height
		width, height = &w, &h
	}
	if tiff := extractTIFFFromImage(data); len(tiff) >= 8 {
		metadata = parseTIFFMetadata(tiff)
	}
	return width, height, metadata
}

func extractTIFFFromImage(data []byte) []byte {
	// JPEG: SOI (FF D8) 后扫描 APP1 (FF E1) 携带 "Exif\x00\x00"。
	if len(data) >= 4 && data[0] == 0xFF && data[1] == 0xD8 {
		i := 2
		for i+4 <= len(data) {
			if data[i] != 0xFF {
				break
			}
			for i < len(data) && data[i] == 0xFF {
				i++
			}
			if i >= len(data) {
				break
			}
			marker := data[i]
			i++
			if marker == 0xD9 || marker == 0xDA {
				break
			}
			if i+2 > len(data) {
				break
			}
			segLen := int(binary.BigEndian.Uint16(data[i : i+2]))
			if segLen < 2 || i+segLen > len(data) {
				break
			}
			payload := data[i+2 : i+segLen]
			if marker == 0xE1 && len(payload) > 6 && bytes.Equal(payload[:6], []byte("Exif\x00\x00")) {
				return payload[6:]
			}
			i += segLen
		}
		return nil
	}

	// PNG: 8 字节签名后扫描 eXIf chunk。
	pngSig := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}
	if len(data) >= 8 && bytes.Equal(data[:8], pngSig) {
		i := 8
		for i+12 <= len(data) {
			chunkLen := int(binary.BigEndian.Uint32(data[i : i+4]))
			chunkType := string(data[i+4 : i+8])
			if chunkLen < 0 || i+12+chunkLen > len(data) {
				break
			}
			if chunkType == "eXIf" {
				return data[i+8 : i+8+chunkLen]
			}
			if chunkType == "IEND" {
				break
			}
			i += 12 + chunkLen
		}
	}
	return nil
}

func parseTIFFMetadata(tiff []byte) *PhotoMetadata {
	if len(tiff) < 8 {
		return nil
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return nil
	}
	if order.Uint16(tiff[2:4]) != 42 {
		return nil
	}
	ifd0Offset := int(order.Uint32(tiff[4:8]))
	ifd0 := parseIFD(tiff, order, ifd0Offset)
	if len(ifd0) == 0 {
		return nil
	}

	var (
		meta           PhotoMetadata
		tiffDateTime   string
		dateOriginal   string
		offsetOriginal string
		focalRaw       *int
		focal35        *int
		exifOffset     int
		gpsOffset      int
	)

	for _, e := range ifd0 {
		switch e.tag {
		case 0x010F: // Make
			if s := readTIFFASCII(tiff, e); s != "" {
				meta.CameraMake = &s
			}
		case 0x0110: // Model
			if s := readTIFFASCII(tiff, e); s != "" {
				meta.CameraModel = &s
			}
		case 0x0132: // DateTime
			tiffDateTime = readTIFFASCII(tiff, e)
		case 0x8769: // ExifIFDPointer
			if v, ok := readTIFFUint(order, tiff, e); ok {
				exifOffset = int(v)
			}
		case 0x8825: // GPSInfoIFDPointer
			if v, ok := readTIFFUint(order, tiff, e); ok {
				gpsOffset = int(v)
			}
		}
	}

	if exifOffset > 0 {
		for _, e := range parseIFD(tiff, order, exifOffset) {
			switch e.tag {
			case 0x829A: // ExposureTime
				if v, ok := readTIFFRational(order, tiff, e, 0); ok && v > 0 {
					meta.ExposureSeconds = &v
				}
			case 0x829D: // FNumber
				if v, ok := readTIFFRational(order, tiff, e, 0); ok && v > 0 {
					meta.Aperture = &v
				}
			case 0x8827: // ISOSpeedRatings
				if v, ok := readTIFFUint(order, tiff, e); ok && v > 0 {
					iso := int(v)
					meta.ISO = &iso
				}
			case 0x9003: // DateTimeOriginal
				dateOriginal = readTIFFASCII(tiff, e)
			case 0x9011: // OffsetTimeOriginal
				offsetOriginal = readTIFFASCII(tiff, e)
			case 0x920A: // FocalLength
				if v, ok := readTIFFRational(order, tiff, e, 0); ok && v > 0 {
					f := int(math.Round(v))
					focalRaw = &f
				}
			case 0xA405: // FocalLengthIn35mmFilm
				if v, ok := readTIFFUint(order, tiff, e); ok && v > 0 {
					f := int(v)
					focal35 = &f
				}
			case 0xA434: // LensModel
				if s := readTIFFASCII(tiff, e); s != "" {
					meta.LensModel = &s
				}
			}
		}
	}

	if focal35 != nil {
		meta.FocalLengthMm = focal35
	} else {
		meta.FocalLengthMm = focalRaw
	}

	rawDate := dateOriginal
	if rawDate == "" {
		rawDate = tiffDateTime
	}
	if t, ok := parseExifDateTime(rawDate, offsetOriginal); ok {
		meta.CapturedAt = &t
	}

	if gpsOffset > 0 {
		var (
			latRef, lonRef string
			lat, lon       float64
			hasLat, hasLon bool
		)
		for _, e := range parseIFD(tiff, order, gpsOffset) {
			switch e.tag {
			case 0x0001: // GPSLatitudeRef
				latRef = strings.ToUpper(strings.TrimSpace(readTIFFASCII(tiff, e)))
			case 0x0002: // GPSLatitude
				if v, ok := readTIFFGPSCoordinate(order, tiff, e); ok {
					lat, hasLat = v, true
				}
			case 0x0003: // GPSLongitudeRef
				lonRef = strings.ToUpper(strings.TrimSpace(readTIFFASCII(tiff, e)))
			case 0x0004: // GPSLongitude
				if v, ok := readTIFFGPSCoordinate(order, tiff, e); ok {
					lon, hasLon = v, true
				}
			}
		}
		if hasLat && hasLon {
			if latRef == "S" {
				lat = -math.Abs(lat)
			} else {
				lat = math.Abs(lat)
			}
			if lonRef == "W" {
				lon = -math.Abs(lon)
			} else {
				lon = math.Abs(lon)
			}
			meta.Latitude = &lat
			meta.Longitude = &lon
		}
	}

	return meta.Normalized()
}

type ifdEntry struct {
	tag        uint16
	typ        uint16
	count      uint32
	valueBytes [4]byte
	valueOff   uint32
}

func parseIFD(tiff []byte, order binary.ByteOrder, offset int) []ifdEntry {
	if offset < 0 || offset+2 > len(tiff) {
		return nil
	}
	count := int(order.Uint16(tiff[offset : offset+2]))
	if count <= 0 || count > 256 || offset+2+count*12 > len(tiff) {
		return nil
	}
	entries := make([]ifdEntry, 0, count)
	pos := offset + 2
	for i := 0; i < count; i++ {
		var e ifdEntry
		e.tag = order.Uint16(tiff[pos : pos+2])
		e.typ = order.Uint16(tiff[pos+2 : pos+4])
		e.count = order.Uint32(tiff[pos+4 : pos+8])
		copy(e.valueBytes[:], tiff[pos+8:pos+12])
		e.valueOff = order.Uint32(tiff[pos+8 : pos+12])
		entries = append(entries, e)
		pos += 12
	}
	return entries
}

func readTIFFASCII(tiff []byte, e ifdEntry) string {
	if e.typ != 2 || e.count == 0 {
		return ""
	}
	var raw []byte
	if e.count <= 4 {
		raw = e.valueBytes[:e.count]
	} else {
		start := int(e.valueOff)
		end := start + int(e.count)
		if start < 0 || end > len(tiff) || end < start {
			return ""
		}
		raw = tiff[start:end]
	}
	raw = bytes.TrimRight(raw, "\x00")
	return strings.TrimSpace(string(raw))
}

func readTIFFUint(order binary.ByteOrder, tiff []byte, e ifdEntry) (uint32, bool) {
	switch e.typ {
	case 3: // SHORT (uint16)
		if e.count == 0 {
			return 0, false
		}
		if e.count <= 2 {
			return uint32(order.Uint16(e.valueBytes[:2])), true
		}
		start := int(e.valueOff)
		if start < 0 || start+2 > len(tiff) {
			return 0, false
		}
		return uint32(order.Uint16(tiff[start : start+2])), true
	case 4: // LONG (uint32)
		if e.count == 0 {
			return 0, false
		}
		if e.count == 1 {
			return e.valueOff, true
		}
		start := int(e.valueOff)
		if start < 0 || start+4 > len(tiff) {
			return 0, false
		}
		return order.Uint32(tiff[start : start+4]), true
	default:
		return 0, false
	}
}

func readTIFFRational(order binary.ByteOrder, tiff []byte, e ifdEntry, idx int) (float64, bool) {
	if (e.typ != 5 && e.typ != 10) || int(e.count) <= idx {
		return 0, false
	}
	start := int(e.valueOff) + idx*8
	if start < 0 || start+8 > len(tiff) {
		return 0, false
	}
	if e.typ == 10 { // SRATIONAL
		num := int32(order.Uint32(tiff[start : start+4]))
		den := int32(order.Uint32(tiff[start+4 : start+8]))
		if den == 0 {
			return 0, false
		}
		return float64(num) / float64(den), true
	}
	num := order.Uint32(tiff[start : start+4])
	den := order.Uint32(tiff[start+4 : start+8])
	if den == 0 {
		return 0, false
	}
	return float64(num) / float64(den), true
}

func readTIFFGPSCoordinate(order binary.ByteOrder, tiff []byte, e ifdEntry) (float64, bool) {
	if e.count < 3 {
		return 0, false
	}
	deg, ok1 := readTIFFRational(order, tiff, e, 0)
	minVal, ok2 := readTIFFRational(order, tiff, e, 1)
	sec, ok3 := readTIFFRational(order, tiff, e, 2)
	if !ok1 || !ok2 || !ok3 {
		return 0, false
	}
	return deg + minVal/60.0 + sec/3600.0, true
}

func parseExifDateTime(raw, offset string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	offset = strings.TrimSpace(offset)
	if offset != "" {
		if t, err := time.Parse("2006:01:02 15:04:05-07:00", raw+offset); err == nil {
			return t.UTC(), true
		}
		if offset == "Z" || offset == "z" {
			if t, err := time.ParseInLocation("2006:01:02 15:04:05", raw, time.UTC); err == nil {
				return t.UTC(), true
			}
		}
	}
	if t, err := time.ParseInLocation("2006:01:02 15:04:05", raw, time.Local); err == nil {
		return t.UTC(), true
	}
	return time.Time{}, false
}
