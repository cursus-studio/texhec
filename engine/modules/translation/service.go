// stores translations for multiple languages
package translation

import (
	"engine/modules/ecs"
	"errors"
	"reflect"
)

var (
	ErrMissingWord        error = errors.New("word isn't registered")
	ErrMissingTranslation error = errors.New("cannot register language without missing translation")
)

type Phrase = string
type TranslatedPhrase = string
type Language = string
type Translation struct {
	Word        Phrase
	Translation TranslatedPhrase
}

func Newtranslation(word Phrase, translation TranslatedPhrase) Translation {
	return Translation{word, translation}
}

//

type LanguageKey = uint16
type PhraseKey = uint32
type LanguageComponent struct {
	Language LanguageKey
}

func NewLanguage(key LanguageKey) LanguageComponent { return LanguageComponent{key} }

//

type SetLanguageEvent struct {
	Language LanguageKey
}

func NewSetLanguageEvent(key LanguageKey) SetLanguageEvent { return SetLanguageEvent{key} }

//

type Service interface {
	RegisterPhrase(Phrase)
	GetWordKey(Phrase) (key PhraseKey, ok bool)

	RegisterLanguage(Language, []Translation)
	GetLanguageKey(Language) (key LanguageKey, ok bool)

	Language() ecs.ComponentArray[LanguageComponent]
	GetTranslation(PhraseKey) TranslatedPhrase
}

func TypeTWord[Type any]() Phrase    { return TypeWord(reflect.TypeFor[Type]()) }
func TypeWord(t reflect.Type) Phrase { return t.String() }
