package accounts_by_email

import (
	"reflect"
	"testing"

	cqrs "github.com/terraskye/eventsourcing"
)

func TestNewProjector(t *testing.T) {
	tests := []struct {
		name   string
		want   *cqrs.EventGroupProcessor
		events []cqrs.Event
	}{
		{},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			processor := NewProjector()

			for _, ev := range tt.events {
				if err := processor.Handle(t.Context(), ev); err != nil {
					t.Fatalf("Handle: %v", err)
				}
			}

			if got := NewProjector(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewProjector() = %v, want %v", got, tt.want)
			}
		})
	}
}
