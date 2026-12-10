package runtime

import (
	"context"
	"errors"
	"testing"
)

type stubModule struct {
	inited bool
}

func (s *stubModule) Init(_ context.Context, _ Info) error {
	s.inited = true
	return nil
}

func (s *stubModule) Run(_ context.Context, _ *Closer) error { return nil }

type failingModule struct{}

func (m *failingModule) Init(_ context.Context, _ Info) error { return nil }

func (m *failingModule) Run(_ context.Context, _ *Closer) error {
	return errors.New("bind failed")
}

func TestApplicationBuild(t *testing.T) {
	ctx := context.Background()
	mod := &stubModule{}
	a := New("test").WithModule(mod)
	if err := a.Build(ctx); err != nil {
		t.Fatal(err)
	}
	if !mod.inited {
		t.Fatal("expected module init")
	}
}

func TestApplicationRunPropagatesModuleError(t *testing.T) {
	ctx := context.Background()
	a := New("test").WithModule(&failingModule{})
	c := NewCloser()
	if err := a.Run(ctx, c); err == nil {
		t.Fatal("expected run error from the failing module")
	}
}
