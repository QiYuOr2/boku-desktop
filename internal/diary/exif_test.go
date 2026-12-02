package diary

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"testing"
	"time"
)

func TestExtractImageInfoWithSyntheticExifJPEG(t *testing.T) {
	// 1. 先生成一个合法的 12x8 JPEG。
	img := image.NewRGBA(image.Rect(0, 0, 12, 8))
	img.Set(0, 0, color.RGBA{R: 10, G: 120, B: 80, A: 255})
	var base bytes.Buffer
	if err := jpeg.Encode(&base, img, nil); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	rawJPEG := base.Bytes()

	// 2. 构造大端 TIFF Exif（含 Make / Model / DateTimeOriginal / OffsetTimeOriginal / FNumber / ExposureTime / ISO / Focal35 / GPS 南纬西经）。
	tiff := buildSyntheticExifTIFF()
	var app1 bytes.Buffer
	app1.Write([]byte{0xFF, 0xE1})
	segPayload := append([]byte("Exif\x00\x00"), tiff...)
	var segLen [2]byte
	binary.BigEndian.PutUint16(segLen[:], uint16(len(segPayload)+2))
	app1.Write(segLen[:])
	app1.Write(segPayload)

	withExif := make([]byte, 0, len(rawJPEG)+app1.Len())
	withExif = append(withExif, rawJPEG[:2]...)
	withExif = append(withExif, app1.Bytes()...)
	withExif = append(withExif, rawJPEG[2:]...)

	w, h, meta := ExtractImageInfo(withExif)
	if w == nil || h == nil || *w != 12 || *h != 8 {
		t.Fatalf("dimensions: got %v x %v, want 12 x 8", w, h)
	}
	if meta == nil {
		t.Fatal("expected non-nil metadata")
	}
	if meta.CameraMake == nil || *meta.CameraMake != "Apple" {
		t.Fatalf("cameraMake: %v", meta.CameraMake)
	}
	if meta.CameraModel == nil || *meta.CameraModel != "iPhone 16 Pro" {
		t.Fatalf("cameraModel: %v", meta.CameraModel)
	}
	if meta.FocalLengthMm == nil || *meta.FocalLengthMm != 24 {
		t.Fatalf("focalLengthMm: %v", meta.FocalLengthMm)
	}
	if meta.Aperture == nil || math.Abs(*meta.Aperture-1.8) > 0.01 {
		t.Fatalf("aperture: %v", meta.Aperture)
	}
	if meta.ExposureSeconds == nil || math.Abs(*meta.ExposureSeconds-0.008) > 0.0005 {
		t.Fatalf("exposureSeconds: %v", meta.ExposureSeconds)
	}
	if meta.ISO == nil || *meta.ISO != 100 {
		t.Fatalf("iso: %v", meta.ISO)
	}
	if meta.Latitude == nil || math.Abs(*meta.Latitude-(-33.5)) > 0.001 {
		t.Fatalf("latitude: %v", meta.Latitude)
	}
	if meta.Longitude == nil || math.Abs(*meta.Longitude-(-151.25)) > 0.001 {
		t.Fatalf("longitude: %v", meta.Longitude)
	}
	wantTime := time.Date(2026, 11, 20, 6, 30, 15, 0, time.UTC)
	if meta.CapturedAt == nil || !meta.CapturedAt.Equal(wantTime) {
		t.Fatalf("capturedAt: got %v, want %v", meta.CapturedAt, wantTime)
	}
}

func TestExtractImageInfoPlainPNGAndInvalidBytes(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 6))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	w, h, meta := ExtractImageInfo(buf.Bytes())
	if w == nil || h == nil || *w != 10 || *h != 6 {
		t.Fatalf("png dimensions: got %v x %v, want 10 x 6", w, h)
	}
	if meta != nil {
		t.Fatalf("expected nil metadata for plain png, got %+v", meta)
	}

	w2, h2, meta2 := ExtractImageInfo([]byte("not an image"))
	if w2 != nil || h2 != nil || meta2 != nil {
		t.Fatalf("expected all nil for invalid bytes, got %v %v %v", w2, h2, meta2)
	}
}

func buildSyntheticExifTIFF() []byte {
	// 简单大端 TIFF 构造器：header (8) + IFD0 + ExifIFD + GPSIFD + 数据区。
	bo := binary.BigEndian
	var dataArea bytes.Buffer

	type entry struct {
		tag   uint16
		typ   uint16
		count uint32
		val   [4]byte
		data  []byte // 若 len > 4 则放到数据区
	}

	makeASCII := func(tag uint16, s string) entry {
		b := append([]byte(s), 0)
		e := entry{tag: tag, typ: 2, count: uint32(len(b))}
		if len(b) <= 4 {
			copy(e.val[:], b)
		} else {
			e.data = b
		}
		return e
	}
	makeShort := func(tag uint16, v uint16) entry {
		e := entry{tag: tag, typ: 3, count: 1}
		bo.PutUint16(e.val[:2], v)
		return e
	}
	makeLong := func(tag uint16, v uint32) entry {
		e := entry{tag: tag, typ: 4, count: 1}
		bo.PutUint32(e.val[:], v)
		return e
	}
	makeRational := func(tag uint16, nums, dens []uint32) entry {
		buf := make([]byte, len(nums)*8)
		for i := range nums {
			bo.PutUint32(buf[i*8:i*8+4], nums[i])
			bo.PutUint32(buf[i*8+4:i*8+8], dens[i])
		}
		return entry{tag: tag, typ: 5, count: uint32(len(nums)), data: buf}
	}

	exifEntries := []entry{
		makeRational(0x829A, []uint32{1}, []uint32{125}), // ExposureTime 1/125
		makeRational(0x829D, []uint32{18}, []uint32{10}), // FNumber 1.8
		makeShort(0x8827, 100),                           // ISO 100
		makeASCII(0x9003, "2026:11:20 14:30:15"),         // DateTimeOriginal
		makeASCII(0x9011, "+08:00"),                      // OffsetTimeOriginal
		makeShort(0xA405, 24),                            // FocalLengthIn35mmFilm
	}
	gpsEntries := []entry{
		makeASCII(0x0001, "S"),
		makeRational(0x0002, []uint32{33, 30, 0}, []uint32{1, 1, 1}), // 33.5 S
		makeASCII(0x0003, "W"),
		makeRational(0x0004, []uint32{151, 15, 0}, []uint32{1, 1, 1}), // 151.25 W
	}

	ifd0Size := 2 + 4*12 + 4
	exifOff := 8 + ifd0Size
	exifSize := 2 + len(exifEntries)*12 + 4
	gpsOff := exifOff + exifSize
	gpsSize := 2 + len(gpsEntries)*12 + 4
	dataStart := gpsOff + gpsSize

	ifd0Entries := []entry{
		makeASCII(0x010F, "Apple"),
		makeASCII(0x0110, "iPhone 16 Pro"),
		makeLong(0x8769, uint32(exifOff)),
		makeLong(0x8825, uint32(gpsOff)),
	}

	writeIFD := func(entries []entry) []byte {
		var buf bytes.Buffer
		var cnt [2]byte
		bo.PutUint16(cnt[:], uint16(len(entries)))
		buf.Write(cnt[:])
		for _, e := range entries {
			var rec [12]byte
			bo.PutUint16(rec[0:2], e.tag)
			bo.PutUint16(rec[2:4], e.typ)
			bo.PutUint32(rec[4:8], e.count)
			if len(e.data) > 0 {
				off := uint32(dataStart + dataArea.Len())
				bo.PutUint32(rec[8:12], off)
				dataArea.Write(e.data)
			} else {
				copy(rec[8:12], e.val[:])
			}
			buf.Write(rec[:])
		}
		buf.Write([]byte{0, 0, 0, 0})
		return buf.Bytes()
	}

	ifd0Bytes := writeIFD(ifd0Entries)
	exifBytes := writeIFD(exifEntries)
	gpsBytes := writeIFD(gpsEntries)

	var out bytes.Buffer
	out.Write([]byte{'M', 'M', 0, 42})
	var firstOff [4]byte
	bo.PutUint32(firstOff[:], 8)
	out.Write(firstOff[:])
	out.Write(ifd0Bytes)
	out.Write(exifBytes)
	out.Write(gpsBytes)
	out.Write(dataArea.Bytes())
	return out.Bytes()
}
