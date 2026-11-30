package vm

import (
	"errors"
	"fmt"

	"github.com/tycheg/reasonr-compiler/internal/model"
	"github.com/tycheg/reasonr-compiler/internal/runtime/bytecode"
)

// Unavailable is the failure of an external query (plan 0026): the system
// did not answer in time, answered with an error or with a value of another
// type. The query that called it fails with the built-in error
// unavailable(system).
type Unavailable struct {
	System string
	Err    error
}

func (e *Unavailable) Error() string {
	return "external system " + e.System + " is unavailable: " + e.Err.Error()
}
func (e *Unavailable) Unwrap() error { return e.Err }

// external calls an external query through the env.
func (r *run) external(s *bytecode.Site, vals []model.Value) (model.Value, error) {
	ti := r.m.schema.Type(s.Type)
	ee, ok := r.env.(model.ExternalEnv)
	if !ok || ti == nil {
		name := "?"
		if ti != nil {
			name = ti.Name
		}
		return model.None, &Unavailable{System: name, Err: errors.New("the engine has no integration for external queries")}
	}
	m := r.a.Mark()
	for _, v := range vals {
		r.a.Push(v)
	}
	args := r.a.End(model.KindRecord, 0, m).Record()
	v, err := ee.ExternalQuery(r.ctx, r.a, s.Type, s.Method, args)
	if err != nil {
		var u *Unavailable
		if errors.As(err, &u) {
			return model.None, err
		}
		return model.None, &Unavailable{System: ti.Name, Err: fmt.Errorf("%w", err)}
	}
	return v, nil
}

// unavailable returns the external query failure in err, or nil.
func unavailable(err error) *Unavailable {
	var u *Unavailable
	if errors.As(err, &u) {
		return u
	}
	return nil
}
