package test

// INSTRUCTIONS
// add here a test
// question that tests cover ?
// - can we bulk removal in any order
// how to solve this ?
// - add 3 hierarchies deep (parent, child, grand child)
// - case 1: remove parent, child
// - case 2: remove child, parent
// - case 3: remove child
// - each case should be wrapped in bulk and have verify in it
// INSTRUCTIONS

// do not modify anything above this line.

// START HERE

import (
	"engine/modules/ecs"
	"testing"
)

func TestBulkRemoveParentThenChild(t *testing.T) {
	setup := NewSetup()
	parent := setup.World.NewEntity()
	child := setup.World.NewEntity()
	grandChild := setup.World.NewEntity()

	setup.Service.SetParent(child, parent)
	setup.Service.SetParent(grandChild, child)

	removed := []ecs.EntityID{parent, child, grandChild}
	verify := func() {
		t.Helper()
		verifyRemovedEntities(t, setup, removed)
		verifyNoDanglingHierarchy(t, setup, removed)
	}

	parentArray := setup.Service.Parent()
	parentArray.PrepareBulk()
	setup.World.RemoveEntity(parent)
	setup.World.RemoveEntity(child)
	parentArray.CommitBulk()

	verify()
}

func TestBulkRemoveChildThenParent(t *testing.T) {
	setup := NewSetup()
	parent := setup.World.NewEntity()
	child := setup.World.NewEntity()
	grandChild := setup.World.NewEntity()

	setup.Service.SetParent(child, parent)
	setup.Service.SetParent(grandChild, child)

	removed := []ecs.EntityID{child, parent, grandChild}
	verify := func() {
		t.Helper()
		verifyRemovedEntities(t, setup, removed)
		verifyNoDanglingHierarchy(t, setup, removed)
	}

	parentArray := setup.Service.Parent()
	parentArray.PrepareBulk()
	setup.World.RemoveEntity(child)
	setup.World.RemoveEntity(parent)
	parentArray.CommitBulk()

	verify()
}

func TestBulkRemoveChild(t *testing.T) {
	setup := NewSetup()
	parent := setup.World.NewEntity()
	child := setup.World.NewEntity()
	grandChild := setup.World.NewEntity()

	setup.Service.SetParent(child, parent)
	setup.Service.SetParent(grandChild, child)

	removed := []ecs.EntityID{child, grandChild}
	verify := func() {
		t.Helper()
		verifyRemovedEntities(t, setup, removed)
		verifyNoDanglingHierarchy(t, setup, removed)

		if !setup.World.EntityExists(parent) {
			t.Errorf("expected parent %v to still exist after removing child", parent)
			return
		}
		if p, ok := setup.Service.GetParent(parent); ok {
			t.Errorf("expected parent %v to have no parent, got %v", parent, p)
		}
		if parents := setup.Service.GetOrderedParents(parent); len(parents) != 0 {
			t.Errorf("expected parent %v to have no ordered parents, got %v", parent, parents)
		}
		if children := setup.Service.Children(parent).GetIndices(); len(children) != 0 {
			t.Errorf("expected parent %v to have no children after removing child, got %v", parent, children)
		}
		if flatChildren := setup.Service.FlatChildren(parent).GetIndices(); len(flatChildren) != 0 {
			t.Errorf("expected parent %v to have no flat children after removing child, got %v", parent, flatChildren)
		}
	}

	parentArray := setup.Service.Parent()
	parentArray.PrepareBulk()
	setup.World.RemoveEntity(child)
	parentArray.CommitBulk()

	verify()
}

func verifyRemovedEntities(t *testing.T, setup Setup, removed []ecs.EntityID) {
	t.Helper()
	for _, entity := range removed {
		if setup.World.EntityExists(entity) {
			t.Errorf("expected entity %v to be removed", entity)
		}
		if comp, ok := setup.Service.Parent().Get(entity); ok {
			t.Errorf("removed entity %v still has parent component %+v", entity, comp)
		}
		if parent, ok := setup.Service.GetParent(entity); ok {
			t.Errorf("removed entity %v still has parent %v", entity, parent)
		}
		if parents := setup.Service.GetOrderedParents(entity); len(parents) != 0 {
			t.Errorf("removed entity %v still has ordered parents %v", entity, parents)
		}
		if parents := setup.Service.GetParents(entity).GetIndices(); len(parents) != 0 {
			t.Errorf("removed entity %v still has parents %v", entity, parents)
		}
		if children := setup.Service.Children(entity).GetIndices(); len(children) != 0 {
			t.Errorf("removed entity %v still has children %v", entity, children)
		}
		if flatChildren := setup.Service.FlatChildren(entity).GetIndices(); len(flatChildren) != 0 {
			t.Errorf("removed entity %v still has flat children %v", entity, flatChildren)
		}
		for _, other := range removed {
			if entity != other && setup.Service.IsChildOf(entity, other) {
				t.Errorf("removed entity %v still reported as child of removed entity %v", entity, other)
			}
		}
	}
}

func verifyNoDanglingHierarchy(t *testing.T, setup Setup, removed []ecs.EntityID) {
	t.Helper()
	for _, entity := range setup.Service.Parent().GetEntities() {
		if !setup.World.EntityExists(entity) {
			t.Errorf("Parent() contains parent component for non-existing entity %v", entity)
		}
		comp, ok := setup.Service.Parent().Get(entity)
		if ok && !setup.World.EntityExists(comp.Parent) {
			t.Errorf("entity %v has parent component pointing to non-existing parent %v", entity, comp.Parent)
		}
	}

	for _, entity := range setup.World.GetEntities() {
		children := setup.Service.Children(entity)
		flatChildren := setup.Service.FlatChildren(entity)
		parent, hasParent := setup.Service.GetParent(entity)
		for _, removedEntity := range removed {
			if children.Get(removedEntity) {
				t.Errorf("existing entity %v still has removed child %v in Children()", entity, removedEntity)
			}
			if flatChildren.Get(removedEntity) {
				t.Errorf("existing entity %v still has removed child %v in FlatChildren()", entity, removedEntity)
			}
			if hasParent && parent == removedEntity {
				t.Errorf("existing entity %v still has removed parent %v", entity, removedEntity)
			}
		}
	}
}
