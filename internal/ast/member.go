package ast

import "github.com/tycheg/reasonr-compiler/internal/source"

// IDDecl is id uuid | sequence | string | Composite | Order.Id.
type IDDecl struct {
	Doc  *CommentGroup
	ID   source.Pos
	Type TypeExpr
}

// FieldDecl is a field: name Type [= value] [@sensitive[(subject)]] [@was(oldName)].
type FieldDecl struct {
	AnnPos   source.Pos // the first annotation in front of it, or NoPos
	Doc      *CommentGroup
	Name     *Ident
	Type     TypeExpr
	Default  Expr      // or nil
	Personal *Personal // or nil
	WasPos   source.Pos
	Was      *Ident // or nil
}

// IndexDecl is index name(keys) [unique error].
type IndexDecl struct {
	AnnPos    source.Pos // the first annotation above it, or NoPos
	Doc       *CommentGroup
	Index     source.Pos
	Name      *Ident
	Lparen    source.Pos
	Keys      []*SortKey
	Rparen    source.Pos
	UniquePos source.Pos
	Error     *Ident // the error on a uniqueness violation, or nil
	// Text is the position of @text: the index is searched by words
	// (plan 0026); NoPos for other indexes.
	Text source.Pos
	// Marks are the index's other annotations, such as @recent (plan 0026):
	// what it is for; the engine's configuration chooses how it is built.
	Marks []*Annotation
}

// IsUnique reports whether the index is unique.
func (d *IndexDecl) IsUnique() bool { return d.UniquePos.IsValid() }

// CommandDecl is a command.
type CommandDecl struct {
	AnnPos  source.Pos // the first annotation above it, or NoPos
	Doc     *CommentGroup
	Command source.Pos
	Access  *AccessList // or nil
	// Create is the position of the word create: a creation command whose
	// identifier the engine issues (docs/plans/0011, §3.8); NoPos for a
	// regular command.
	Create source.Pos
	Name   *Ident
	// Was is the old name of a public command for clients of earlier API
	// versions (… was Cancel, RFC §31.3.1); nil when none.
	Was *Ident
	// When is the guard @when(…) of a state machine (plan 0031), or nil.
	When *Annotation
	// Title is @title("…"): the call as people read it, its parameters in
	// braces; a *BasicLit or an *InterpString, nil when none.
	Title  Expr
	MCP    *MCP // @mcp("…") or @mcp(hidden), or nil
	Params *ParamList
	Body   *Block
}

// EventDecl is an event; the body is optional.
type EventDecl struct {
	Doc    *CommentGroup
	Title  Expr // @title("…"), what happened as people read it; or nil
	Event  source.Pos
	Name   *Ident
	Params *ParamList
	Body   *Block // or nil
}

// NotificationDecl is a notification.
type NotificationDecl struct {
	Doc          *CommentGroup
	Title        Expr // @title("…"), the text people get; or nil
	Notification source.Pos
	Name         *Ident
	Params       *ParamList
}

// ErrorDecl is an error; the parameters are optional.
type ErrorDecl struct {
	Doc   *CommentGroup
	Title Expr // @title("…"), the text people get; or nil
	// Invariant is @invariant: the error guards an invariant no sequence
	// of public calls breaks, so no test can expect it and the coverage
	// of the model does not ask for one; NoPos when none.
	Invariant source.Pos
	Error     source.Pos
	Name      *Ident
	Params    *ParamList // or nil
}

// QueryDecl is a query.
type QueryDecl struct {
	AnnPos source.Pos // the first annotation above it, or NoPos
	Doc    *CommentGroup
	Query  source.Pos
	Access *AccessList // or nil
	Name   *Ident
	Params *ParamList
	Result TypeExpr
	Was    *Ident // the old name for clients of earlier API versions; nil when none
	MCP    *MCP   // @mcp("…") or @mcp(hidden), or nil
	Body   *Block
	// ScopeActor is set on the query a scope lowers to (plan 0029): me is
	// an identifier of this actor type; nil for other queries.
	ScopeActor *Ident
	// Cache is @cache(duration) of an external query (plan 0026), or nil.
	// An external query has no Body.
	Cache *Annotation
	// Sorts is @sorts(name: [keys], …) (plan 0026): the orders a parameter
	// of the generated enumeration <Type><Query>Sort chooses; nil when none.
	Sorts *Annotation
}

// RuleDecl is a rule (an extension point).
type RuleDecl struct {
	Doc    *CommentGroup
	Rule   source.Pos
	Name   *Ident
	Params *ParamList
	Result TypeExpr
	Body   *Block
}

// OnDecl is a reaction to an event: on placed (extensions) or
// on Ordering.Order.placed (an event of an entity model in another bounded context).
type OnDecl struct {
	Doc   *CommentGroup
	On    source.Pos
	Path  []*Ident // bounded context (and system) and entity before the event; empty for an own event
	Event *Ident
	// State is the state of on enter(state) and on leave(state) of a state
	// machine (plan 0031): Event is then "enter" or "leave"; nil otherwise.
	State *Ident
	Body  *Block
}

// ActorAsDecl is an ACL member: actor Auth.User as Customer — a calling
// actor of the source acts as an actor of its own bounded context with the
// same identifier.
type ActorAsDecl struct {
	Doc   *CommentGroup
	Actor source.Pos
	From  []*Ident // the source actor: Auth.User
	To    *Ident   // the actor of its own bounded context
}

// CheckDecl is a value object invariant: check expression.
type CheckDecl struct {
	Doc   *CommentGroup
	Check source.Pos
	Cond  Expr
}

// MethodDecl is a value object method: name(parameters) Type.
type MethodDecl struct {
	Doc    *CommentGroup
	Name   *Ident
	Params *ParamList
	Result TypeExpr
	Body   *Block
}

// RequestDecl is a request to an external system: request name(parameters).
// In a fake it is a request implementation with a body. Timeout is the old
// form "timeout 30s" (error E1203).
type RequestDecl struct {
	Doc        *CommentGroup
	Request    source.Pos
	Name       *Ident
	Params     *ParamList
	TimeoutPos source.Pos
	Timeout    Expr   // or nil
	Body       *Block // implementation in a fake, or nil
}

// BadMember is a member that could not be parsed.
type BadMember struct {
	From, To source.Pos
}

func (m *IDDecl) Pos() source.Pos           { return m.ID }
func (m *FieldDecl) Pos() source.Pos        { return annStart(m.AnnPos, m.Name.Pos()) }
func (m *IndexDecl) Pos() source.Pos        { return annStart(m.AnnPos, m.Index) }
func (m *CommandDecl) Pos() source.Pos      { return annStart(m.AnnPos, m.Command) }
func (m *EventDecl) Pos() source.Pos        { return m.Event }
func (m *NotificationDecl) Pos() source.Pos { return m.Notification }
func (m *ErrorDecl) Pos() source.Pos        { return m.Error }
func (m *QueryDecl) Pos() source.Pos        { return annStart(m.AnnPos, m.Query) }
func (m *RuleDecl) Pos() source.Pos         { return m.Rule }
func (m *OnDecl) Pos() source.Pos           { return m.On }
func (m *CheckDecl) Pos() source.Pos        { return m.Check }
func (m *ActorAsDecl) Pos() source.Pos      { return m.Actor }
func (m *MethodDecl) Pos() source.Pos       { return m.Name.Pos() }
func (m *RequestDecl) Pos() source.Pos      { return m.Request }
func (m *BadMember) Pos() source.Pos        { return m.From }

func (m *IDDecl) End() source.Pos { return m.Type.End() }
func (m *FieldDecl) End() source.Pos {
	if m.AnnPos.IsValid() {
		if m.Default != nil {
			return m.Default.End()
		}
		return m.Type.End()
	}
	switch {
	case m.Was != nil:
		return m.Was.End()
	case m.Personal != nil:
		return m.Personal.End()
	case m.Default != nil:
		return m.Default.End()
	}
	return m.Type.End()
}
func (m *IndexDecl) End() source.Pos {
	if m.Error != nil && !m.AnnPos.IsValid() {
		return m.Error.End()
	}
	return m.Rparen + 1
}
func (m *CommandDecl) End() source.Pos { return m.Body.End() }
func (m *EventDecl) End() source.Pos {
	if m.Body != nil {
		return m.Body.End()
	}
	return m.Params.End()
}
func (m *NotificationDecl) End() source.Pos { return m.Params.End() }
func (m *ErrorDecl) End() source.Pos {
	if m.Params != nil {
		return m.Params.End()
	}
	return m.Name.End()
}
func (m *QueryDecl) End() source.Pos {
	if m.Body == nil {
		return m.Result.End() // an external query
	}
	return m.Body.End()
}
func (m *RuleDecl) End() source.Pos  { return m.Body.End() }
func (m *OnDecl) End() source.Pos    { return m.Body.End() }
func (m *CheckDecl) End() source.Pos { return m.Cond.End() }
func (m *ActorAsDecl) End() source.Pos {
	if n := len(m.From); n > 0 {
		return maxPos(m.To.End(), m.From[n-1].End())
	}
	return m.To.End()
}
func (m *MethodDecl) End() source.Pos { return m.Body.End() }
func (m *RequestDecl) End() source.Pos {
	if m.Body != nil {
		return m.Body.End()
	}
	if m.Timeout != nil {
		return m.Timeout.End()
	}
	return m.Params.End()
}
func (m *BadMember) End() source.Pos { return m.To }

func (*IDDecl) memberNode()           {}
func (*FieldDecl) memberNode()        {}
func (*IndexDecl) memberNode()        {}
func (*CommandDecl) memberNode()      {}
func (*EventDecl) memberNode()        {}
func (*NotificationDecl) memberNode() {}
func (*ErrorDecl) memberNode()        {}
func (*QueryDecl) memberNode()        {}
func (*RuleDecl) memberNode()         {}
func (*OnDecl) memberNode()           {}
func (*CheckDecl) memberNode()        {}
func (*ActorAsDecl) memberNode()      {}
func (*MethodDecl) memberNode()       {}
func (*RequestDecl) memberNode()      {}
func (*BadMember) memberNode()        {}

// MachineDecl is a state machine of an enumeration field (plan 0031):
// machine(status, [searching: [offered, cancelled], …]). A state that is not
// a key of the map is final.
type MachineDecl struct {
	Doc     *CommentGroup
	Machine source.Pos
	Field   *Ident
	Map     *MapLit
	Start   *BracketExpr // start: [states] — the states a record is created in; none — the first
	Rparen  source.Pos
}

// GroupDecl names a set of states of a machine: group(agent, [available, dialing]).
type GroupDecl struct {
	Doc    *CommentGroup
	Group  source.Pos
	Name   *Ident
	States *BracketExpr
	Rparen source.Pos
}

// TimeoutDecl is a timeout of a state: timeout(offered, after: 31s, run:
// offerExpired()), timeout(assigned, at: pickupAt - 10m, go: searching),
// timeout(waiting, every: 20s, run: prompt()). Args are the named arguments
// after the state.
type TimeoutDecl struct {
	Doc     *CommentGroup
	Timeout source.Pos
	State   *Ident
	Args    []*Arg
	Rparen  source.Pos
}

// Arg returns the named argument, or nil.
func (d *TimeoutDecl) Arg(name string) *Arg {
	for _, a := range d.Args {
		if a.Name != nil && a.Name.Name == name {
			return a
		}
	}
	return nil
}

func (m *MachineDecl) Pos() source.Pos { return m.Machine }
func (m *MachineDecl) End() source.Pos { return m.Rparen + 1 }
func (m *GroupDecl) Pos() source.Pos   { return m.Group }
func (m *GroupDecl) End() source.Pos   { return m.Rparen + 1 }
func (m *TimeoutDecl) Pos() source.Pos { return m.Timeout }
func (m *TimeoutDecl) End() source.Pos { return m.Rparen + 1 }

func (*MachineDecl) memberNode() {}
func (*GroupDecl) memberNode()   {}
func (*TimeoutDecl) memberNode() {}
