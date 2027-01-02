package test

import (
	"engine/modules/collider"
	"engine/modules/groups"
	"slices"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestRay(t *testing.T) {
	s := NewSetup()

	if collisions := s.Collider().RaycastAll(collider.NewRay(
		mgl32.Vec3{-25, -25, 10}, mgl32.Vec3{0, 0, -1}, 10, groups.DefaultGroups()),
	); len(collisions) != 1 || collisions[0].Entity != s.E1 {
		t.Fatalf("expected %v ray collision with %v", collisions, s.E1)
	}
	if collisions := s.Collider().RaycastAll(collider.NewRay(
		mgl32.Vec3{0, 0, 10}, mgl32.Vec3{0, 0, -1}, 10, groups.DefaultGroups()),
	); len(collisions) != 2 ||
		!slices.ContainsFunc(collisions, func(c collider.ObjectRayCollision) bool { return c.Entity == s.E1 }) ||
		!slices.ContainsFunc(collisions, func(c collider.ObjectRayCollision) bool { return c.Entity == s.E2 }) {
		t.Fatalf("expected %v ray collision with [%v %v]", collisions, s.E1, s.E2)
	}
	if collisions := s.Collider().RaycastAll(collider.NewRay(
		mgl32.Vec3{50, 50, 10}, mgl32.Vec3{0, 0, -1}, 10, groups.DefaultGroups()),
	); len(collisions) != 3 ||
		!slices.ContainsFunc(collisions, func(c collider.ObjectRayCollision) bool { return c.Entity == s.E1 }) ||
		!slices.ContainsFunc(collisions, func(c collider.ObjectRayCollision) bool { return c.Entity == s.E2 }) ||
		!slices.ContainsFunc(collisions, func(c collider.ObjectRayCollision) bool { return c.Entity == s.E3 }) {
		t.Fatalf("expected %v ray collision with [%v %v %v]", collisions, s.E1, s.E2, s.E3)
	}
	if collisions := s.Collider().RaycastAll(collider.NewRay(
		mgl32.Vec3{100, 100, 10}, mgl32.Vec3{0, 0, -1}, 10, groups.DefaultGroups()),
	); len(collisions) != 2 ||
		!slices.ContainsFunc(collisions, func(c collider.ObjectRayCollision) bool { return c.Entity == s.E2 }) ||
		!slices.ContainsFunc(collisions, func(c collider.ObjectRayCollision) bool { return c.Entity == s.E3 }) {
		t.Fatalf("expected %v ray collision with [%v %v]", collisions, s.E2, s.E3)
	}
	if collisions := s.Collider().RaycastAll(collider.NewRay(
		mgl32.Vec3{200, 200, 10}, mgl32.Vec3{0, 0, -1}, 10, groups.DefaultGroups()),
	); len(collisions) != 0 {
		t.Fatalf("expected no ray collisions instead of %v", collisions)
	}
	if collisions := s.Collider().RaycastAll(collider.NewRay(
		mgl32.Vec3{25, 25, 10}, mgl32.Vec3{0, 0, -1}, 10, groups.DefaultGroups()),
	); len(collisions) != 2 ||
		!slices.ContainsFunc(collisions, func(c collider.ObjectRayCollision) bool { return c.Entity == s.E1 }) ||
		!slices.ContainsFunc(collisions, func(c collider.ObjectRayCollision) bool { return c.Entity == s.E2 }) {
		t.Fatalf("expected %v ray collision with [%v %v]", collisions, s.E1, s.E2)
	}
}

// func TestCollisions(t *testing.T) {
// 	s := NewSetup()
// 	s.Collider().CollidesWithObject()
// }
