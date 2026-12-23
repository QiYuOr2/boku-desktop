package presentation

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

// IconMotion 描述 kubai-icons 图标在悬停时的物理微动效语义。
type IconMotion uint8

const (
	// IconMotionPop 通用轻抬微放（布局网格、二维码、截图、预览、最大化、信息等）。
	IconMotionPop IconMotion = iota
	// IconMotionSpin 刷新 / 同步：顺时针弹性旋动 +180°。
	IconMotionSpin
	// IconMotionGear 设置齿轮：顺时针机械转动 +60°。
	IconMotionGear
	// IconMotionTilt 日记 / 便签 / 钥匙 / 复制 / 剪贴板 / 翻译 / 编辑：轻倾 + 微抬。
	IconMotionTilt
	// IconMotionNudgeRight 退出 / 外链 / 向右箭头：向右轻推。
	IconMotionNudgeRight
	// IconMotionNudgeLeft 返回箭头：向左轻推。
	IconMotionNudgeLeft
	// IconMotionNudgeDown 最小化：向下轻压。
	IconMotionNudgeDown
	// IconMotionShake 删除 / 垃圾桶：轻摇提示。
	IconMotionShake
	// IconMotionClose 关闭 ×：顺时针利落旋动 +90°。
	IconMotionClose
)

// LayeredKind 标识特定 kubai-icons 图标的分部件（分 <path> 图层）悬停编排类型。
type LayeredKind uint8

const (
	LayeredNone LayeredKind = iota
	// LayeredBookFlip 日记书本（diary.svg）：书壳静止，右页绕中脊 3D 翻页。
	LayeredBookFlip
	// LayeredExitArrow 退出（quit.svg）：门框静止，内部箭头向右滑出。
	LayeredExitArrow
	// LayeredTrashLid 删除（diary-trash.svg）：桶身静止，桶盖绕左侧铰链掀开。
	LayeredTrashLid
	// LayeredClipboard 剪贴板（clipboard.svg）：板身静止，顶部夹子弹起，文字行错峰轻移。
	LayeredClipboard
	// LayeredStickyNote 折角便签（lightbulb.svg）：右下折角微卷，两行文字错峰轻移。
	LayeredStickyNote
	// LayeredGridBreathe 看板四格（layout.svg）：四块小格从中心向外微扩呼吸。
	LayeredGridBreathe
	// LayeredGear 设置齿轮（settings.svg）：外圈齿轮转动，中心轴孔保持稳定。
	LayeredGear
	// LayeredCopySheets 复制（copy.svg）：前后两页纸向外错开分离。
	LayeredCopySheets
	// LayeredCameraShutter 截图相机（screenshot.svg）：机身轻抬，中间镜头光圈微扩。
	LayeredCameraShutter
	// LayeredQRScan 二维码（qr.svg）：三个定位框静止，右下数据点群微扩脉冲。
	LayeredQRScan
	// LayeredKeyTurn 钥匙（key.svg）：以钥匙柄为轴心微旋开锁。
	LayeredKeyTurn
	// LayeredPencilWrite 编辑铅笔（diary-edit.svg）：以笔尖为支点轻摆书写。
	LayeredPencilWrite
)

type layeredSpec struct {
	kind   LayeredKind
	layers []*ui.SVG
}

var layeredRegistry sync.Map // map[*ui.SVG]layeredSpec

// RegisterLayeredIcon 将一份原始 kubai-icons SVG 按顶层 <path> 自动拆分为多层 *ui.SVG 并缓存，
// 后续通过 AnimatedIcon 渲染同一 *ui.SVG 时即可在悬停时对每个部件施加独立物理动效。
func RegisterLayeredIcon(svg *ui.SVG, raw []byte, kind LayeredKind) {
	if svg == nil || len(raw) == 0 || kind == LayeredNone {
		return
	}
	parts, err := splitSVGPathLayers(raw)
	if err != nil || len(parts) == 0 {
		return
	}
	parsed := make([]*ui.SVG, 0, len(parts))
	for _, p := range parts {
		layer, err := ui.ParseSVG(p)
		if err != nil {
			return
		}
		parsed = append(parsed, layer)
	}
	layeredRegistry.Store(svg, layeredSpec{kind: kind, layers: parsed})
}

// splitSVGPathLayers 将单层 <svg><path .../>...</svg> 拆分为与原 path 等数量的独立 SVG 文档，
// 每份保留原 root <svg> 属性（viewBox、stroke、stroke-width 等）以保证坐标与线宽完全一致。
func splitSVGPathLayers(raw []byte) ([][]byte, error) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var rootStart xml.StartElement
	var paths []xml.StartElement
	depth := 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if depth == 0 && t.Name.Local == "svg" {
				rootStart = t.Copy()
			} else if depth == 1 && (t.Name.Local == "path" || t.Name.Local == "circle" || t.Name.Local == "rect" || t.Name.Local == "line" || t.Name.Local == "polyline" || t.Name.Local == "polygon") {
				paths = append(paths, t.Copy())
			}
			depth++
		case xml.EndElement:
			depth--
		}
	}
	if rootStart.Name.Local != "svg" || len(paths) == 0 {
		return nil, fmt.Errorf("svg has no splitable child shapes")
	}

	var openRoot strings.Builder
	openRoot.WriteString("<svg")
	for _, attr := range rootStart.Attr {
		name := attr.Name.Local
		if attr.Name.Space != "" && attr.Name.Space != "http://www.w3.org/2000/svg" {
			continue
		}
		if name == "xmlns" {
			openRoot.WriteString(` xmlns="`)
			openRoot.WriteString(xmlEscapeAttr(attr.Value))
			openRoot.WriteByte('"')
			continue
		}
		openRoot.WriteByte(' ')
		openRoot.WriteString(name)
		openRoot.WriteString(`="`)
		openRoot.WriteString(xmlEscapeAttr(attr.Value))
		openRoot.WriteByte('"')
	}
	if !strings.Contains(openRoot.String(), "xmlns=") {
		openRoot.WriteString(` xmlns="http://www.w3.org/2000/svg"`)
	}
	openRoot.WriteByte('>')
	prefix := openRoot.String()

	out := make([][]byte, 0, len(paths))
	for _, sh := range paths {
		var b strings.Builder
		b.WriteString(prefix)
		b.WriteByte('<')
		b.WriteString(sh.Name.Local)
		for _, attr := range sh.Attr {
			b.WriteByte(' ')
			b.WriteString(attr.Name.Local)
			b.WriteString(`="`)
			b.WriteString(xmlEscapeAttr(attr.Value))
			b.WriteByte('"')
		}
		b.WriteString("/></svg>")
		out = append(out, []byte(b.String()))
	}
	return out, nil
}

func xmlEscapeAttr(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

const iconHoverMotionKey = "kubai-icon-hover"

// ApplyIconMotion 为单个 ui.Icon 附加整体悬停物理弹簧动效，
// 零布局偏移，并由 MyGo 自动遵循系统 ReduceMotion 偏好。
func ApplyIconMotion(icon ui.Element, hovered bool, motion IconMotion) ui.Element {
	if !icon.Valid() {
		return icon
	}
	target := float32(0)
	if hovered {
		target = 1
	}
	p := icon.Spring(iconHoverMotionKey, target, iconSpringOptions(motion))
	if p == 0 {
		return icon
	}
	return icon.Transform(iconMotionTransform(motion, p))
}

// AnimatedIcon 绘制带悬停物理微动效的 kubai-icon：
// 若该 *ui.SVG 已注册分图层编排，则对每个物理部件施加独立的弹簧变换（翻页、开盖、箭头滑出等）；
// 否则回退到整体语义弹簧微动效。
func AnimatedIcon(c *ui.Context, mark *ui.SVG, size float32, ink ui.Color, hovered bool, motion IconMotion) ui.Element {
	if mark != nil {
		if rawSpec, ok := layeredRegistry.Load(mark); ok {
			spec := rawSpec.(layeredSpec)
			return drawLayeredIcon(c, spec, size, ink, hovered)
		}
	}
	icon := ui.Icon(c, mark).Size(size, size).Shrink(0).TextColor(ink)
	return ApplyIconMotion(icon, hovered, motion)
}

func drawLayeredIcon(c *ui.Context, spec layeredSpec, size float32, ink ui.Color, hovered bool) ui.Element {
	target := float32(0)
	if hovered {
		target = 1
	}
	box := ui.Box(c).Size(size, size).Shrink(0)
	p := box.Spring(iconHoverMotionKey, target, layeredSpringOptions(spec.kind))
	box.Children(func() {
		for idx, layer := range spec.layers {
			el := ui.Icon(c, layer).Absolute().Top(0).Left(0).Size(size, size).TextColor(ink)
			if p != 0 {
				ox, oy, tr, changed := layeredPartTransform(spec.kind, idx, len(spec.layers), p, size)
				if changed {
					if ox != 0.5 || oy != 0.5 {
						el.TransformOrigin(ox, oy)
					}
					el.Transform(tr)
				}
			}
		}
	})
	return box
}

func layeredSpringOptions(kind LayeredKind) ui.SpringOptions {
	switch kind {
	case LayeredBookFlip:
		return ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.24}
	case LayeredGear:
		return ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.20}
	case LayeredTrashLid:
		return ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.36}
	case LayeredExitArrow:
		return ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: 0.30}
	case LayeredGridBreathe, LayeredCopySheets:
		return ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.32}
	case LayeredCameraShutter, LayeredQRScan:
		return ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.34}
	default:
		return ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.32}
	}
}

// layeredPartTransform 返回单个部件图层在进度 p（0..1）下的变换原点、矩阵及是否发生位移。
func layeredPartTransform(kind LayeredKind, idx, total int, p, size float32) (ox, oy float32, tr ui.Transform, changed bool) {
	ox, oy = 0.5, 0.5
	unit := size / 24.0
	if unit <= 0 {
		unit = 1
	}
	switch kind {
	case LayeredBookFlip:
		// diary.svg: [0] 书壳, [1] 书脊, [2] 右侧底页, [3] 翻动的右页。
		if idx == total-1 && total >= 4 {
			return 0.5, 0.5, ui.Perspective(size * 6).Then(ui.RotationY(-145 * p)), true
		}
		return ox, oy, tr, false

	case LayeredExitArrow:
		// quit.svg: [0] 门框静止, [1] 箭头向右滑出。
		if idx == 1 {
			return ox, oy, ui.Translation(2.8*unit*p, 0), true
		}
		return ox, oy, tr, false

	case LayeredTrashLid:
		// diary-trash.svg: [0..2] 桶身与肋条, [3] 桶盖绕左上角掀开。
		if idx == total-1 && total >= 2 {
			return 0.22, 0.25, ui.Translation(0, -1.6*unit*p).Then(ui.Rotation(-20 * p)), true
		}
		return ox, oy, tr, false

	case LayeredClipboard:
		// clipboard.svg: [0] 板身, [1] 金属夹上弹, [2] 第一行文字, [3] 第二行文字。
		switch idx {
		case 1:
			return 0.5, 0.25, ui.Translation(0, -1.6*unit*p), true
		case 2:
			return ox, oy, ui.Translation(1.2*unit*p, 0), true
		case 3:
			return ox, oy, ui.Translation(2.0*unit*p, 0), true
		}
		return ox, oy, tr, false

	case LayeredStickyNote:
		// lightbulb.svg（折角便签）: [0] 纸身, [1] 右下折角微卷, [2..3] 两条线轻移。
		switch idx {
		case 0:
			return ox, oy, ui.Translation(0, -0.5*unit*p), true
		case 1:
			s := 1 + 0.14*p
			return 0.78, 0.78, ui.Translation(-0.6*unit*p, -0.9*unit*p).Then(ui.Scaling(s, s)), true
		case 2:
			return ox, oy, ui.Translation(1.0*unit*p, -0.5*unit*p), true
		case 3:
			return ox, oy, ui.Translation(1.7*unit*p, -0.5*unit*p), true
		}
		return ox, oy, tr, false

	case LayeredGridBreathe:
		// layout.svg: 四块网格各自向四角微扩呼吸。
		d := 1.1 * unit * p
		switch idx {
		case 0:
			return ox, oy, ui.Translation(-d, -d), true
		case 1:
			return ox, oy, ui.Translation(d, -d), true
		case 2:
			return ox, oy, ui.Translation(-d, d), true
		case 3:
			return ox, oy, ui.Translation(d, d), true
		}
		return ox, oy, tr, false

	case LayeredGear:
		// settings.svg: [0] 外圈齿轮转动, [1] 内圈轴心不动。
		if idx == 0 {
			return 0.5, 0.5, ui.Rotation(60 * p), true
		}
		return ox, oy, tr, false

	case LayeredCopySheets:
		// copy.svg: [0] 后页左上微退, [1] 前页右下微进。
		switch idx {
		case 0:
			return ox, oy, ui.Translation(-1.1*unit*p, -1.1*unit*p), true
		case 1:
			return ox, oy, ui.Translation(1.3*unit*p, 1.3*unit*p), true
		}
		return ox, oy, tr, false

	case LayeredCameraShutter:
		// screenshot.svg: [0] 机身微抬, [1] 镜头圆环缩放对焦。
		switch idx {
		case 0:
			return ox, oy, ui.Translation(0, -0.6*unit*p), true
		case 1:
			s := 1 + 0.22*p
			return 0.5, 0.54, ui.Translation(0, -0.6*unit*p).Then(ui.Scaling(s, s)), true
		}
		return ox, oy, tr, false

	case LayeredQRScan:
		// qr.svg: [0..2] 定位框静止, [3..5] 数据点微扩脉冲。
		if idx >= 3 {
			s := 1 + 0.18*p
			return 0.73, 0.73, ui.Scaling(s, s), true
		}
		return ox, oy, tr, false

	case LayeredKeyTurn:
		// key.svg: 绕钥匙环中心转动开锁。
		return 0.62, 0.38, ui.Rotation(-18 * p), true

	case LayeredPencilWrite:
		// diary-edit.svg: 绕笔尖轻摆书写。
		return 0.18, 0.85, ui.Rotation(14 * p), true
	}
	return ox, oy, tr, false
}

func iconSpringOptions(motion IconMotion) ui.SpringOptions {
	switch motion {
	case IconMotionSpin:
		return ui.SpringOptions{Duration: 380 * time.Millisecond, Bounce: 0.22}
	case IconMotionGear:
		return ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.20}
	case IconMotionTilt:
		return ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.34}
	case IconMotionNudgeRight, IconMotionNudgeLeft:
		return ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.28}
	case IconMotionNudgeDown:
		return ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.24}
	case IconMotionShake:
		return ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.38}
	case IconMotionClose:
		return ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.18}
	default:
		return ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: 0.30}
	}
}

func iconMotionTransform(motion IconMotion, p float32) ui.Transform {
	switch motion {
	case IconMotionSpin:
		return ui.Rotation(180 * p)
	case IconMotionGear:
		return ui.Rotation(60 * p)
	case IconMotionTilt:
		s := 1 + 0.07*p
		return ui.Translation(0, -0.8*p).Then(ui.Rotation(-10 * p)).Then(ui.Scaling(s, s))
	case IconMotionNudgeRight:
		return ui.Translation(2.2*p, 0)
	case IconMotionNudgeLeft:
		return ui.Translation(-2.2*p, 0)
	case IconMotionNudgeDown:
		return ui.Translation(0, 1.5*p)
	case IconMotionShake:
		s := 1 + 0.08*p
		return ui.Rotation(12 * p).Then(ui.Scaling(s, s))
	case IconMotionClose:
		return ui.Rotation(90 * p)
	default:
		s := 1 + 0.10*p
		return ui.Translation(0, -1.0*p).Then(ui.Scaling(s, s))
	}
}
