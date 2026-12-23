package ui

import "boku/internal/presentation"

// ProviderMeta 集中声明单个面板在卡片头、看板标题、布局管理器与设置开关中的展示元数据。
// 新增面板时只需在装配层注册一条元数据，避免在多个文件重复维护厂商 switch 分支。
type ProviderMeta struct {
	ShortTitle     string
	DisplayTitle   string
	LayoutSubtitle string
	SwitchLabel    string
	SwitchNote     string
	Mark           presentation.PanelMark
}
