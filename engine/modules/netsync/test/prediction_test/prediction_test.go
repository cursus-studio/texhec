package prediction_test

import (
	"engine/modules/netsync/internal/prediction"
	"testing"

	"github.com/ogiusek/events"
)

func TestPredictions(t *testing.T) {
	w := NewWorld(t)

	var lastCompValue Component
	w.AssertState(NewValue(lastCompValue))

	w.PredictionID.QueueID(prediction.IgnoreEventID)
	events.Emit(w.Events(), Op2Event{})
	w.AssertWorldState(lastCompValue.Op2(), Queued(0), Flushed{})

	lastCompValue = lastCompValue.Op2().Op1()

	w.PredictionID.QueueID(prediction.IgnoreEventID)
	events.Emit(w.Events(), Op1Event{})
	w.AssertWorldState(lastCompValue, Queued(0), Flushed{})

	// client predicts ticks and server sends them and [TickEvent] should be applied only once per its emission
	{
		events.Emit(w.Events(), TickEvent{})
		w.AssertWorldState(lastCompValue.Tick(), Queued(1), Flushed{})

		events.Emit(w.Events(), TickEvent{})
		w.AssertWorldState(lastCompValue.Tick().Tick(), Queued(2), Flushed{})

		lastCompValue = lastCompValue.Tick().Tick()

		w.Prediction.QueueServerEvent(prediction.ServerEvent{Event: TickEvent{}})
		w.AssertWorldState(lastCompValue, Queued(1), Flushed{})

		w.Prediction.QueueServerEvent(prediction.ServerEvent{Event: TickEvent{}})
		w.AssertWorldState(lastCompValue, Queued(0), Flushed{})
	}

	// test reconcile
	{
		for range MaxPredictions {
			events.Emit(w.Events(), Op2Event{})
		}
		// expecte reconcile
		events.Emit(w.Events(), Op2Event{})
		w.AssertWorldState(lastCompValue, Queued(0), Flushed{})
	}

	// client sends [prediction.ClientEvent] while server executed [prediction.ServerEvent] :
	// - client emits [prediction.ClientEvent] and sends it to [prediction.Service.QueuePrediction]
	//   creates [prediction.Prediction]
	// - server sends [prediction.ServerEvent] to [prediction.Service.QueueServerEvent]
	//   removes [prediction.Prediction]
	//   creates it again [prediction.Prediction]
	// - server mirrors [prediction.ClientEvent] and send it to [prediction.Service.QueueServerEvent]
	//   removes [prediction.Prediction]
	{
		events.Emit(w.Events(), Op2Event{})
		predictionID := w.AssertWorldState(
			lastCompValue.Op2(), Queued(1), Flushed{Op2Event{}})[0]

		w.Prediction.QueueServerEvent(prediction.ServerEvent{Event: Op1Event{}})
		w.AssertWorldState(
			lastCompValue.Op1().Op2(), Queued(1), Flushed{})

		lastCompValue = lastCompValue.Op1().Op2()

		err := w.Prediction.ServerResponseToPrediction(predictionID, true)
		w.AssertSuccess(err)
		w.AssertWorldState(lastCompValue, Queued(0), Flushed{})
	}

	// client sends a normal event and then a tick event.
	// server confirms the tick event before the normal event (ticks can be emited out of order):
	// - client emits [prediction.ClientEvent] and sends it to [prediction.Service.QueuePrediction]
	//   creates [prediction.Prediction]
	// - client emits tick [prediction.ClientEvent] and sends it to [prediction.Service.QueuePrediction]
	//   creates [prediction.Prediction]
	// - client emits [prediction.ClientEvent] and sends it to [prediction.Service.QueuePrediction]
	//   creates [prediction.Prediction]
	// - server sends tick [prediction.ServerEvent] to [prediction.Service.QueueServerEvent]
	//   confirms the tick [prediction.Prediction] out of order
	// - server rejects the first [prediction.ClientEvent] and removes the normal [prediction.Prediction] in order.
	//   the confirmed tick must stay applied even though its prediction was dequeued earlier
	// - server responds to [prediction.ClientEvent] and removes the normal [prediction.Prediction] in order
	{
		events.Emit(w.Events(), Op2Event{})
		firstPredictionID := w.AssertWorldState(
			lastCompValue.Op2(), Queued(1), Flushed{Op2Event{}})[0]

		events.Emit(w.Events(), TickEvent{})
		w.AssertWorldState(lastCompValue.Op2().Tick(), Queued(2), Flushed{})

		// tick prediction is confirmed out of order, no re-application is needed
		w.Prediction.QueueServerEvent(prediction.ServerEvent{Event: TickEvent{}})
		w.AssertWorldState(lastCompValue.Tick().Op2(), Queued(1), Flushed{})

		events.Emit(w.Events(), Op1Event{})
		secondPredictionID := w.AssertWorldState(
			lastCompValue.Tick().Op2().Op1(), Queued(2),
			Flushed{Op1Event{}})[0]

		// rejecting the first normal event must keep the confirmed tick applied
		err := w.Prediction.ServerResponseToPrediction(firstPredictionID, true)
		w.AssertSuccess(err)
		w.AssertWorldState(lastCompValue.Tick().Op2().Op1(), Queued(1), Flushed{})

		err = w.Prediction.ServerResponseToPrediction(secondPredictionID, true)
		w.AssertSuccess(err)
		w.AssertWorldState(lastCompValue.Tick().Op2().Op1(), Queued(0), Flushed{})

		lastCompValue = lastCompValue.Tick().Op2().Op1()
	}

	// client prediction in between ticks
	{
		events.Emit(w.Events(), TickEvent{})
		w.AssertWorldState(lastCompValue.Tick(), Queued(1), Flushed{})

		events.Emit(w.Events(), Op2Event{})
		predictionID := w.AssertWorldState(
			lastCompValue.Tick().Op2(), Queued(2), Flushed{Op2Event{}})[0]

		events.Emit(w.Events(), TickEvent{})
		w.AssertWorldState(lastCompValue.Tick().Op2().Tick(), Queued(3), Flushed{})

		w.Prediction.QueueServerEvent(prediction.ServerEvent{Event: TickEvent{}})
		w.AssertWorldState(lastCompValue.Tick().Op2().Tick(), Queued(2), Flushed{})

		err := w.Prediction.ServerResponseToPrediction(predictionID, true)
		w.AssertSuccess(err)
		w.AssertWorldState(lastCompValue.Tick().Op2().Tick(), Queued(1), Flushed{})

		lastCompValue = lastCompValue.Tick().Op2().Tick()

		w.Prediction.QueueServerEvent(prediction.ServerEvent{Event: TickEvent{}})
		w.AssertWorldState(lastCompValue, Queued(0), Flushed{})
	}

	// client sends [prediction.ClientEvent] and server rejects it :
	// - client emits [prediction.ClientEvent] and sends it to [prediction.Service.QueuePrediction]
	//   creates [prediction.Prediction]
	// - server sends [prediction.Service.PredictionResponse] with rejected
	//   removes [prediction.Prediction]
	//   creates again other [prediction.Prediction]
	{
		events.Emit(w.Events(), Op1Event{})
		serverResponse := w.AssertWorldState(
			lastCompValue.Op1(), Queued(1), Flushed{Op1Event{}})[0]

		w.Prediction.QueueServerEvent(prediction.ServerEvent{Event: Op1Event{}})
		w.AssertWorldState(
			lastCompValue.Op1().Op1(), Queued(1), Flushed{})

		lastCompValue = lastCompValue.Op1()

		err := w.Prediction.ServerResponseToPrediction(serverResponse, false)
		w.AssertSuccess(err)
		w.AssertWorldState(lastCompValue, Queued(0), Flushed{})
	}

	// server sends [prediction.ServerEvent] :
	// - server sends [prediction.ServerEvent] and send it to [prediction.Service.QueueServerEvent]
	{
		lastCompValue = lastCompValue.Op1()

		w.Prediction.QueueServerEvent(prediction.ServerEvent{Event: Op1Event{}})
		w.AssertWorldState(
			lastCompValue, Queued(0), Flushed{})
	}
}
