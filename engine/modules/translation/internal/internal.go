package internal

import (
	"engine"
	"engine/modules/ecs"
	"engine/modules/translation"
	"fmt"

	"github.com/ogiusek/ioc/v2"
)

type service struct {
	engine.EngineWorld `inject:""`
	language           ecs.ComponentArray[translation.LanguageComponent]

	languagesKeys map[translation.Language]translation.LanguageKey
	wordKeys      map[translation.Word]translation.WordKey
	translations  [] /*language index*/ [] /*word index*/ string
}

func NewService(c ioc.Dic) translation.Service {
	s := ioc.GetServices[*service](c)
	s.language = ecs.GetComponentArray[translation.LanguageComponent](s.World())
	s.languagesKeys = make(map[translation.Language]translation.LanguageKey)
	s.wordKeys = make(map[translation.Word]translation.WordKey)
	return s
}

func (s *service) RegisterWord(word translation.Word) {
	if _, ok := s.wordKeys[word]; ok {
		return
	}
	if len(s.languagesKeys) != 0 {
		var lang translation.Language
		for lang = range s.languagesKeys {
			break
		}
		panic(fmt.Sprintf("lang: \"%v\", word: \"%v\"", lang, word))
	}
	i := len(s.wordKeys)
	if i > int(^translation.WordKey(0)) {
		panic("words overflow")
	}
	key := translation.WordKey(i)
	s.wordKeys[word] = key
}
func (s *service) GetWordKey(word translation.Word) (translation.WordKey, bool) {
	key, ok := s.wordKeys[word]
	return key, ok
}

//

func (s *service) RegisterLanguage(
	lang translation.Language, translations []translation.Translation) {
	if _, ok := s.languagesKeys[lang]; ok {
		return
	}

	provided := make(map[translation.Word]string, len(translations))
	for _, t := range translations {
		s.RegisterWord(t.Word)
		provided[t.Word] = t.Translation
	}

	languageTranslations := make([]string, len(s.wordKeys))
	for word, key := range s.wordKeys {
		tr := provided[word]
		languageTranslations[key] = tr
	}

	i := len(s.translations)
	if i > int(^translation.LanguageKey(0)) {
		panic("languages overflow")
	}
	key := translation.LanguageKey(i)
	s.languagesKeys[lang] = key
	s.translations = append(s.translations, languageTranslations)
	if key == 0 {
		s.Language().Set(s.World().NewEntity(), translation.NewLanguage(key))
	}
}
func (s *service) GetLanguageKey(lang translation.Language) (translation.LanguageKey, bool) {
	key, ok := s.languagesKeys[lang]
	return key, ok
}

//

func (s *service) Language() ecs.ComponentArray[translation.LanguageComponent] {
	return s.language
}

func (s *service) GetTranslation(wordKey translation.WordKey) (string, error) {
	_, lang, ok := s.Language().GetSingleton()
	if !ok {
		return "", translation.ErrMissingTranslation
	}

	languageKey := lang.Language
	if int(languageKey) >= len(s.translations) {
		return "", translation.ErrMissingTranslation
	}
	languageWords := s.translations[languageKey]
	if int(wordKey) >= len(languageWords) {
		return "", translation.ErrMissingWord
	}
	word := languageWords[wordKey]
	if word == "" {
		return "", translation.ErrMissingWord
	}
	return word, nil
}
