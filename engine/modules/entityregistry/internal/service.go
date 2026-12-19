package internal

import (
	"engine"
	"engine/modules/ecs"
	"engine/modules/entityregistry"
	"engine/modules/uuid"
	"errors"
	"fmt"
	"reflect"

	"github.com/ogiusek/ioc/v2"
)

type service struct {
	engine.EngineWorld `inject:""`

	tags        []string
	handlers    []func(ecs.EntityID, string)
	presentTags map[string]any
}

func NewService(c ioc.Dic) entityregistry.Service {
	s := ioc.GetServices[*service](c)
	s.presentTags = make(map[string]any)
	return s
}

func (s *service) Register(structTagKey string, handler func(entity ecs.EntityID, structTagValue string)) {
	if _, ok := s.presentTags[structTagKey]; ok {
		s.Logger().Log(errors.Join(
			fmt.Errorf("already registered struct tag key"),
			fmt.Errorf("struct tag is already registered \"%v\"", structTagKey),
		))
		return
	}

	s.presentTags[structTagKey] = nil
	s.tags = append(s.tags, structTagKey)
	s.handlers = append(s.handlers, handler)
}

func fieldUUIDSeed(structType reflect.Type, field reflect.StructField) []byte {
	name := structType.String()
	if pkgPath := structType.PkgPath(); pkgPath != "" {
		name = pkgPath + "." + structType.Name()
	}
	return []byte(name + "." + field.Name)
}

func (s *service) populateValue(v reflect.Value) error {
	t := v.Type()
	var err error

	for i := range t.NumField() {
		fieldValue := v.Field(i)
		fieldType := t.Field(i)
		if fieldType.Type != reflect.TypeFor[ecs.EntityID]() {
			_, ok := fieldType.Tag.Lookup("ignore")
			if !ok && fieldType.Type.Kind() == reflect.Struct {
				if e := s.populateValue(fieldValue); e != nil {
					err = e
				}
			}
			continue
		}
		uuidValue := s.UUID().NewDeterministicUUID(fieldUUIDSeed(t, fieldType))
		if entity, ok := s.UUID().Entity(uuidValue); ok {
			fieldValue.Set(reflect.ValueOf(entity))
			continue
		}

		entity := s.World().NewEntity()
		fieldValue.Set(reflect.ValueOf(entity))
		s.UUID().UUID().Set(entity, uuid.NewUUID(uuidValue))

		for tagIndex, tagName := range s.tags {
			tagValue, ok := fieldType.Tag.Lookup(tagName)
			if !ok {
				continue
			}
			tagHandler := s.handlers[tagIndex]
			tagHandler(entity, tagValue)
		}
	}

	return err
}

func (s *service) Populate(structPointer any) error {
	v := reflect.ValueOf(structPointer)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return entityregistry.ErrExpectedPointerToAStruct
	}

	return s.populateValue(v.Elem())
}
