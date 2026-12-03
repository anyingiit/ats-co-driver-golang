package voice

import (
	"errors"
	"testing"
	"time"
)

type fakeClock struct{ now time.Time }

func (f *fakeClock) Now() time.Time { return f.now }

type errorSink struct{}

func (errorSink) Speak(string) error { return errors.New("sink failed") }

func TestDirectorCoverage(t *testing.T) {
	now := time.Unix(1700000000, 0)
	clock := &fakeClock{now: now}
	var spoken []string
	sink := SinkFunc(func(text string) error { spoken = append(spoken, text); return nil })

	d := NewDirector(sink, clock, "")
	if d.Output() != "device" {
		t.Fatalf("default output = %q", d.Output())
	}
	d.SetOutput("pc")
	if d.Output() != "pc" {
		t.Fatalf("output = %q", d.Output())
	}

	if ok, err := d.Say("hello", false); !ok || err != nil {
		t.Fatalf("first say = %v/%v", ok, err)
	}
	if ok, err := d.Say("hello", false); ok || err != nil {
		t.Fatalf("rate-limited say = %v/%v", ok, err)
	}
	clock.now = now.Add(6 * time.Second)
	if ok, err := d.Say("hello", false); !ok || err != nil {
		t.Fatalf("say after window = %v/%v", ok, err)
	}
	if ok, err := d.Say("", false); ok || err != nil {
		t.Fatalf("empty say = %v/%v", ok, err)
	}
	if got := d.Spoken(); len(got) != 2 {
		t.Fatalf("spoken = %v", got)
	}

	off := NewDirector(sink, clock, "off")
	if ok, err := off.Say("x", true); ok || err != nil {
		t.Fatalf("off say = %v/%v", ok, err)
	}

	failing := NewDirector(errorSink{}, clock, "device")
	if ok, err := failing.Say("boom", true); ok || err == nil {
		t.Fatalf("failing sink say = %v/%v", ok, err)
	}

	nilSink := NewDirector(nil, clock, "device")
	if ok, err := nilSink.Say("quiet", true); !ok || err != nil {
		t.Fatalf("nil sink say = %v/%v", ok, err)
	}
}
