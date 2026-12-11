package internal

import (
	"engine"
	"engine/modules/ecs"
	"engine/modules/translation"
	"fmt"

	"github.com/ogiusek/events"
	"github.com/ogiusek/ioc/v2"
)

type service struct {
	engine.EngineWorld `inject:""`
	language           ecs.ComponentArray[translation.LanguageComponent]

	languagesKeys map[translation.Language]translation.LanguageKey
	wordKeys      map[translation.Phrase]translation.PhraseKey
	translations  [] /*language index*/ [] /*word index*/ string
}

func NewService(c ioc.Dic) translation.Service {
	s := ioc.GetServices[*service](c)
	s.language = ecs.GetComponentArray[translation.LanguageComponent](s.World())
	s.languagesKeys = make(map[translation.Language]translation.LanguageKey)
	s.wordKeys = make(map[translation.Phrase]translation.PhraseKey)

	events.Listen(s.EventsBuilder(), func(event translation.SetLanguageEvent) {
		entity, _, ok := s.Language().GetSingleton()
		if !ok {
			entity = s.World().NewEntity()
		}
		s.Language().Set(entity, translation.NewLanguage(event.Language))
	})
	return s
}

func (s *service) RegisterPhrase(word translation.Phrase) {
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
	if i > int(^translation.PhraseKey(0)) {
		panic("words overflow")
	}
	key := translation.PhraseKey(i)
	s.wordKeys[word] = key
}
func (s *service) GetWordKey(word translation.Phrase) (translation.PhraseKey, bool) {
	key, ok := s.wordKeys[word]
	return key, ok
}

//

func (s *service) RegisterLanguage(
	lang translation.Language, translations []translation.Translation) {
	if _, ok := s.languagesKeys[lang]; ok {
		return
	}

	provided := make(map[translation.Phrase]string, len(translations))
	for _, t := range translations {
		s.RegisterPhrase(t.Word)
		provided[t.Word] = t.Translation
	}

	languageTranslations := make([]string, len(s.wordKeys))
	for word, key := range s.wordKeys {
		if tr, ok := provided[word]; ok {
			languageTranslations[key] = tr
			continue
		}
		panic("missing word translation")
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

func (s *service) GetTranslation(wordKey translation.PhraseKey) string {
	_, lang, _ := s.Language().GetSingleton()
	return s.translations[lang.Language][wordKey]
}
