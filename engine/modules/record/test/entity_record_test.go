package test

import (
	"testing"
)

func TestEntityForwardRecording(t *testing.T) {
	s := NewSetup()
	initialState := Component{Counter: 6}
	middleState := Component{Counter: 7}
	finalState := Component{Counter: 8}

	s.ComponentArray.Set(s.World.NewEntity(), initialState)

	entity := s.World.NewEntity()
	s.ComponentArray.Set(entity, initialState)

	recording1ID := s.Record.StartRecording(s.Config)
	recording2ID := s.Record.StartRecording(s.Config)

	s.ComponentArray.Set(entity, middleState)
	s.Record.Stop(s.Record.StartRecording(s.Config))
	s.ComponentArray.Set(entity, finalState)

	recording1, ok := s.Record.Stop(recording1ID)
	if !ok {
		t.Fatal("expected recording to exist")
	}
	recording2, ok := s.Record.Stop(recording2ID)
	if !ok {
		t.Fatal("expected recording to exist")
	}

	if len(recording1.Entities.GetIndices()) != 1 || recording1.Entities.GetIndices()[0] != entity {
		t.Fatalf("expected array entities to be only entity [%v] not %v", entity, recording1.Entities.GetIndices())
	}
	if val := recording1.Entities.GetValues()[0]; len(recording1.Entities.GetValues()) != 1 ||
		len(val) != 1 || val[0].Value != finalState || !val[0].Modified {
		t.Fatalf("expected array components to be only component [%v] not %v", finalState, recording1.Entities.GetValues())
	}
	if len(recording2.Entities.GetIndices()) != 1 || recording2.Entities.GetIndices()[0] != entity {
		t.Fatalf("expected array entities to be only entity [%v] not %v", entity, recording2.Entities.GetIndices())
	}
	if val := recording2.Entities.GetValues()[0]; len(recording2.Entities.GetValues()) != 1 ||
		len(val) != 1 || val[0].Value != finalState || !val[0].Modified {
		t.Fatalf("expected array components to be only component [%v] not %v", finalState, recording2.Entities.GetValues())
	}
}

func TestDoesPeekRemove(t *testing.T) {
	s := NewSetup()
	middleState := Component{Counter: 7}

	peekRecordingID := s.Record.StartRecording(s.Config)

	emptyBackwardsRecordingID := s.Record.StartBackwardsRecording(s.Config)
	entity := s.World.NewEntity()
	s.ComponentArray.Set(entity, middleState)
	emptyBackwardRecording, ok := s.Record.Stop(emptyBackwardsRecordingID)
	if !ok {
		t.Fatalf("expected recording to exist")
	}

	peekRecording, ok := s.Record.Peek(peekRecordingID)
	if !ok {
		t.Fatalf("expected recording to exist")
	}
	emptyForwardRecordingID := s.Record.StartRecording(s.Config)
	s.World.RemoveEntity(entity)
	emptyForwardRecording, ok := s.Record.Stop(emptyForwardRecordingID)
	if !ok {
		t.Fatalf("expected recording to exist")
	}

	emptyPeekRecording, ok := s.Record.Stop(peekRecordingID)
	if !ok {
		t.Fatalf("expected recording to exist")
	}

	//

	if len(peekRecording.Entities.GetIndices()) != 1 || peekRecording.Entities.GetIndices()[0] != entity {
		t.Fatalf("expected array entities to be only entity [%v] not %v", entity, peekRecording.Entities.GetIndices())
	}
	if val := peekRecording.Entities.GetValues()[0]; len(peekRecording.Entities.GetValues()) != 1 ||
		len(val) != 1 || val[0].Value != middleState || !val[0].Modified {
		t.Fatalf("expected array components to be only component [%v] not %v", middleState, peekRecording.Entities.GetValues())
	}

	// adding and removing object leaves track after it
	if len(emptyPeekRecording.Entities.GetIndices()) != 1 || emptyPeekRecording.Entities.GetIndices()[0] != entity {
		t.Fatalf("expected array entities to be only entity [%v] not %v", entity, emptyPeekRecording.Entities.GetIndices())
	}
	if val := emptyPeekRecording.Entities.GetValues()[0]; len(emptyPeekRecording.Entities.GetValues()) != 1 ||
		len(val) != 0 || val != nil {
		t.Fatalf("expected array components to be only component [] not %v", emptyPeekRecording.Entities.GetValues())
	}

	if len(emptyForwardRecording.Entities.GetIndices()) != 1 || emptyForwardRecording.Entities.GetIndices()[0] != entity {
		t.Fatalf("expected array entities to be only entity [%v] not %v", entity, emptyForwardRecording.Entities.GetIndices())
	}
	if val := emptyForwardRecording.Entities.GetValues()[0]; len(emptyForwardRecording.Entities.GetValues()) != 1 || val != nil {
		t.Fatalf("expected array components to be only component [%v] not %v", nil, peekRecording.Entities.GetValues())
	}

	if len(emptyBackwardRecording.Entities.GetIndices()) != 1 || emptyBackwardRecording.Entities.GetIndices()[0] != entity {
		t.Fatalf("expected array entities to be only entity [%v] not %v", entity, emptyBackwardRecording.Entities.GetIndices())
	}
	if val := emptyBackwardRecording.Entities.GetValues()[0]; len(emptyBackwardRecording.Entities.GetValues()) != 1 || val != nil {
		t.Fatalf("expected array components to be only component [%v] not %v", nil, peekRecording.Entities.GetValues())
	}
}

func TestEntityBackwardsRecording(t *testing.T) {
	s := NewSetup()
	initialState := Component{Counter: 6}
	middleState := Component{Counter: 7}
	finalState := Component{Counter: 9}

	s.ComponentArray.Set(s.World.NewEntity(), initialState)

	entity := s.World.NewEntity()
	s.ComponentArray.Set(entity, initialState)

	recording1ID := s.Record.StartBackwardsRecording(s.Config)
	recording2ID := s.Record.StartBackwardsRecording(s.Config)

	s.ComponentArray.Set(entity, middleState)
	s.Record.Stop(s.Record.StartRecording(s.Config))
	s.ComponentArray.Set(entity, finalState)

	recording1, ok := s.Record.Stop(recording1ID)
	if !ok {
		t.Fatal("expected recording to exist")
	}
	recording2, ok := s.Record.Stop(recording2ID)
	if !ok {
		t.Fatal("expected recording to exist")
	}

	if len(recording1.Entities.GetIndices()) != 1 || recording1.Entities.GetIndices()[0] != entity {
		t.Fatalf("expected array entities to be only entity [%v] not %v", entity, recording1.Entities.GetIndices())
	}
	if val := recording1.Entities.GetValues()[0]; len(recording1.Entities.GetValues()) != 1 ||
		len(val) != 1 || val[0].Value != initialState || !val[0].Modified {
		t.Fatalf("expected array components to be only component [%v] not %v", initialState, recording1.Entities.GetValues())
	}
	if len(recording2.Entities.GetIndices()) != 1 || recording2.Entities.GetIndices()[0] != entity {
		t.Fatalf("expected array entities to be only entity [%v] not %v", entity, recording2.Entities.GetIndices())
	}
	if val := recording2.Entities.GetValues()[0]; len(recording2.Entities.GetValues()) != 1 ||
		len(val) != 1 || val[0].Value != initialState || !val[0].Modified {
		t.Fatalf("expected array components to be only component [%v] not %v", initialState, recording2.Entities.GetValues())
	}

	s.Record.Apply(s.Config, recording1)

	if c, ok := s.ComponentArray.Get(entity); !ok || c != initialState {
		t.Fatalf("unexpected component on apply. expected %v %t got %v %t", initialState, true, c, ok)
	}
}

func TestEntityGetState(t *testing.T) {
	s := NewSetup()
	initialState := Component{Counter: 6}

	recordingID := s.Record.StartRecording(s.Config)

	entity := s.World.NewEntity()
	s.ComponentArray.Set(entity, initialState)

	recording, _ := s.Record.Stop(recordingID)

	if len(recording.Entities.GetIndices()) != 1 || recording.Entities.GetIndices()[0] != entity {
		t.Errorf("expected array entities to be only entity [%v] not %v", entity, recording.Entities.GetIndices())
		return
	}
	if val := recording.Entities.GetValues()[0]; len(recording.Entities.GetValues()) != 1 ||
		len(val) != 1 || val[0].Value != initialState || !val[0].Modified {
		t.Errorf("expected array components to be only component [%v] not %v", initialState, recording.Entities.GetValues())
		return
	}

	s.ComponentArray.Remove(entity)
	s.Record.Apply(s.Config, recording)
	if ei := s.ComponentArray.GetEntities(); len(ei) != 1 {
		t.Errorf("unexpected entities on apply. expected one entity got %v", ei)
		return
	}
	if c, ok := s.ComponentArray.Get(s.ComponentArray.GetEntities()[0]); !ok || c != initialState {
		t.Errorf("unexpected component on apply. expected %v %t got %v %t", initialState, true, c, ok)
		return
	}
}
