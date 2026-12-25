package test

import (
	"engine/modules/ecs"
	"engine/modules/entityregistry"
	"engine/modules/uuid"
	"errors"
	"testing"
)

func TestUnusedFieldError(t *testing.T) {
	type TestedStruct struct {
		Field ecs.EntityID `tt:""`
	}
	s := NewSetup()
	instance := TestedStruct{}
	if err := s.EntityRegistry().Populate(&instance); err != nil {
		t.Errorf("unexpected err \"%v\"", err)
	}
}

func TestUsedField(t *testing.T) {
	type TestedStruct struct {
		Field ecs.EntityID `tag:"value"`
	}
	s := NewSetup()
	instance := TestedStruct{}
	if err := s.EntityRegistry().Populate(&instance); err != nil {
		t.Errorf("unexpected err \"%v\"", err)
	}
}

func TestWrongInput(t *testing.T) {
	type TestedStruct struct {
		Field ecs.EntityID `tag:"value"`
	}
	s := NewSetup()
	instance := TestedStruct{}
	if err := s.EntityRegistry().Populate(instance); !errors.Is(err, entityregistry.ErrExpectedPointerToAStruct) {
		t.Errorf("unexpected err \"%v\"", err)
	}
}

func TestRegistryFieldsHaveDistinctUUIDs(t *testing.T) {
	type Nested struct {
		Same ecs.EntityID `tag:"value"`
	}
	type TestedStruct struct {
		A      ecs.EntityID `tag:"value"`
		B      ecs.EntityID `tag:"value"`
		C, D   ecs.EntityID
		Nested Nested
	}

	s := NewSetup()
	instance := TestedStruct{}
	if err := s.EntityRegistry().Populate(&instance); err != nil {
		t.Fatalf("unexpected err %v", err)
	}

	seen := make(map[uuid.UUID]ecs.EntityID)
	for _, entity := range []ecs.EntityID{
		instance.A, instance.B, instance.C, instance.D, instance.Nested.Same} {
		comp, ok := s.UUID().UUID().Get(entity)
		if !ok {
			t.Fatalf("entity %v is missing a UUID", entity)
		}
		if other, ok := seen[comp.ID]; ok {
			t.Errorf("entities %v and %v share UUID %v", other, entity, comp.ID)
		}
		seen[comp.ID] = entity
	}
}
