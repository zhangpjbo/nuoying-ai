package template

type Item struct {
	ID            int64    `json:"id"`
	CategoryCode  string   `json:"category_code"`
	Name          string   `json:"name"`
	Code          string   `json:"code"`
	Description   string   `json:"description"`
	TemplateLevel string   `json:"template_level"`
	StyleTags     []string `json:"style_tags"`
	HighlightTag  string   `json:"highlight_tag"`
	Fit           string   `json:"fit"`
	Scene         string   `json:"scene"`
	EtaText       string   `json:"eta_text"`
}

func List() []Item {
	return []Item{
		{
			ID:            1,
			CategoryCode:  "hot",
			Name:          "韩式简约",
			Code:          "korean-minimal",
			Description:   "妆造干净、面部容错率高，最适合首单试拍。",
			TemplateLevel: "normal",
			StyleTags:     []string{"korean", "minimal"},
			HighlightTag:  "首推",
			Fit:           "适合首次转化 / 像本人优先",
			Scene:         "纯色影棚 + 柔光窗景",
			EtaText:       "2 分钟预览",
		},
		{
			ID:            2,
			CategoryCode:  "outdoor",
			Name:          "森系草坪",
			Code:          "garden-story",
			Description:   "自然光与草坪场景更容易让用户觉得温柔、真实。",
			TemplateLevel: "normal",
			StyleTags:     []string{"garden", "forest"},
			HighlightTag:  "高转化",
			Fit:           "适合情侣感 / 社交分享",
			Scene:         "草坪 + 花艺 + 午后逆光",
			EtaText:       "3 分钟预览",
		},
		{
			ID:            3,
			CategoryCode:  "print",
			Name:          "中式禧服",
			Code:          "chinese-ceremony",
			Description:   "适合高客单价与线下打印，封面感强。",
			TemplateLevel: "premium",
			StyleTags:     []string{"chinese", "ceremony"},
			HighlightTag:  "打印友好",
			Fit:           "适合摆台 / 父母长辈偏好",
			Scene:         "禧堂 + 龙凤褂 + 大红布景",
			EtaText:       "4 分钟预览",
		},
		{
			ID:            4,
			CategoryCode:  "vip",
			Name:          "轻奢主纱",
			Code:          "light-luxury",
			Description:   "礼服层次更丰富，适合做主视觉和首图成交。",
			TemplateLevel: "premium",
			StyleTags:     []string{"luxury", "studio"},
			HighlightTag:  "会员专享",
			Fit:           "适合封面图 / 高级感",
			Scene:         "高定礼服 + 金属棚拍",
			EtaText:       "3 分钟预览",
		},
		{
			ID:            5,
			CategoryCode:  "outdoor",
			Name:          "海边日落",
			Code:          "beach-sunset",
			Description:   "偏电影感，适合做差异化模板和高分享率传播。",
			TemplateLevel: "premium",
			StyleTags:     []string{"beach", "sunset"},
			HighlightTag:  "氛围感",
			Fit:           "适合年轻客群 / 情绪氛围",
			Scene:         "日落海岸 + 长头纱",
			EtaText:       "4 分钟预览",
		},
		{
			ID:            6,
			CategoryCode:  "hot",
			Name:          "城市夜景",
			Code:          "city-night",
			Description:   "适合内容传播，偏时尚街拍与夜景情绪。",
			TemplateLevel: "normal",
			StyleTags:     []string{"city", "night"},
			HighlightTag:  "新风格",
			Fit:           "适合内容传播 / 年轻化",
			Scene:         "城市光斑 + 夜景街拍",
			EtaText:       "3 分钟预览",
		},
	}
}
