package live

import "context"

// paragraphPause 表示下一句另起一段所需的静音停顿阈值（秒）。
// 更短的句尾停顿只收束当前句（由识别器 --stream-final-on-silence-ms 控制），
// 句末标点仍可将同一段内的内容拆成多句。
const paragraphPause = 1.0

// speechClock 仅由识别器 stdout goroutine 串行访问，记录上一段语音结束时间与段落切换状态。
type speechClock struct {
	end       float64
	have      bool
	open      bool
	paragraph bool
}

type pauseKey struct{}

func withPauses(ctx context.Context) context.Context {
	return context.WithValue(ctx, pauseKey{}, &speechClock{})
}

func pauses(ctx context.Context) *speechClock {
	clock, _ := ctx.Value(pauseKey{}).(*speechClock)
	return clock
}

func (c *speechClock) partial(event asrEvent) bool {
	c.open = true
	return c.noteBreak(event)
}

func (c *speechClock) silence(event asrEvent) {
	if !event.hasT || c.open || !c.have {
		return
	}
	if event.T-c.end >= paragraphPause {
		c.paragraph = true
	}
}

func (c *speechClock) final(event asrEvent) bool {
	br := c.noteBreak(event)
	if event.hasT1 {
		c.end = event.T1
		c.have = true
	}
	c.open = false
	c.paragraph = false
	return br
}

func (c *speechClock) noteBreak(event asrEvent) bool {
	if c.paragraph {
		return true
	}
	return event.hasT0 && c.have && event.T0-c.end >= paragraphPause
}
