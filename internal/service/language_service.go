package service

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/abadojack/whatlanggo"
)

type LanguageDetector interface {
	DetectSystemTag(title, markdownContent string) string
}

type whatlangDetector struct {
	options whatlanggo.Options
}

var (
	reCodeBlockForLang  = regexp.MustCompile("(?s)```.*?```")
	reInlineCodeForLang = regexp.MustCompile("`[^`]+`")
	reURLForLang        = regexp.MustCompile(`https?://\S+`)
)

func NewLanguageDetector() LanguageDetector {
	return &whatlangDetector{
		//options: whatlanggo.Options{
		//	Whitelist: map[whatlanggo.Lang]bool{
		//		whatlanggo.Rus: true,
		//		whatlanggo.Bel: true,
		//		whatlanggo.Eng: true,
		//	},
		//},
	}
}

func (d *whatlangDetector) DetectSystemTag(title, markdownContent string) string {
	cleaned := reCodeBlockForLang.ReplaceAllString(markdownContent, " ")
	cleaned = reInlineCodeForLang.ReplaceAllString(cleaned, " ")
	cleaned = reURLForLang.ReplaceAllString(cleaned, " ")

	plain := strings.TrimSpace(title + " " + StripMarkdown(cleaned))
	if utf8.RuneCountInString(plain) < 15 {
		return ""
	}

	info := whatlanggo.DetectWithOptions(plain, d.options)
	if !info.IsReliable() && info.Confidence < 0.35 {
		return ""
	}

	return "lang:" + info.Lang.Iso6393()
}
