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

type Word = string
type Language = string
type Translation struct {
	Word        Word
	Translation string
}

func Newtranslation(word Word, translation string) Translation { return Translation{word, translation} }

//

type LanguageKey = uint16
type WordKey = uint32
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
	RegisterWord(Word)
	GetWordKey(Word) (key WordKey, ok bool)

	RegisterLanguage(Language, []Translation)
	GetLanguageKey(Language) (key LanguageKey, ok bool)

	Language() ecs.ComponentArray[LanguageComponent]
	GetTranslation(WordKey) string
}

func TypeTWord[Type any]() Word    { return TypeWord(reflect.TypeFor[Type]()) }
func TypeWord(t reflect.Type) Word { return t.String() }
