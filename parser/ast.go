package parser

import "fmt"

// Represents a location in the source code
type Position struct {
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Offset int    `json:"offset"`
	Length int    `json:"length"`         // Length of the range
	File   string `json:"file,omitempty"` // Source file name
}

// Base interface implemented by all AST nodes
type Node interface {
	Pos() Position
	End() Position
	String() string
}

// Interface implemented by all statement nodes
type Statement interface {
	Node
	statementNode()
}

// Interface implemented by all expression nodes
type Expression interface {
	Node
	expressionNode()
}

// Interface implemented by all type-describing nodes
type TypeNode interface {
	Node
	typeNode()
}

// Provides the common Position and EndPos fields for all nodes
type BaseNode struct {
	Position Position `json:"position"`
	EndPos   Position `json:"end_position"`
}

// Returns the starting position of the node
func (n *BaseNode) Pos() Position { return n.Position }

// Returns the ending position of the node
func (n *BaseNode) End() Position { return n.EndPos }

// --- Program Root Node ---

type Program struct {
	BaseNode
	Version      *Version          `json:"version,omitempty"`
	Statements   []Statement       `json:"statements"`
	Comments     []Comment         `json:"comments,omitempty"`
	LineComments map[int][]Comment `json:"-"`
}

func (p *Program) String() string { return "Program" }

// Represents the OPENQASM version declaration
type Version struct {
	BaseNode
	Number string `json:"number"`
}

func (v *Version) String() string { return "Version: " + v.Number }

// Represents a source code comment
type Comment struct {
	BaseNode
	Text string `json:"text"`
}

func (c *Comment) String() string { return "Comment: " + c.Text }

// --- Scope Node ---

// Represents a block of statements enclosed in {}
type Scope struct {
	BaseNode
	Statements []Statement `json:"statements"`
}

func (s *Scope) statementNode() {}
func (s *Scope) String() string { return "Scope" }

// --- Primitive Expressions (Literals and Identifiers) ---

// Represents a name (e.g. variable or gate name)
type Identifier struct {
	BaseNode
	Name string `json:"name"`
}

func (i *Identifier) expressionNode() {}
func (i *Identifier) String() string  { return "Identifier: " + i.Name }

// Represents an integer value
type IntegerLiteral struct {
	BaseNode
	Value int64 `json:"value"`
}

func (i *IntegerLiteral) expressionNode() {}
func (i *IntegerLiteral) String() string  { return fmt.Sprintf("Integer: %d", i.Value) }

// Represents a floating-point value
type FloatLiteral struct {
	BaseNode
	Value float64 `json:"value"`
}

func (f *FloatLiteral) expressionNode() {}
func (f *FloatLiteral) String() string  { return fmt.Sprintf("Float: %g", f.Value) }

// Represents a boolean value
type BooleanLiteral struct {
	BaseNode
	Value bool `json:"value"`
}

func (b *BooleanLiteral) expressionNode() {}
func (b *BooleanLiteral) String() string  { return fmt.Sprintf("Boolean: %t", b.Value) }

// Represents a bitstring
type BitstringLiteral struct {
	BaseNode
	Value string `json:"value"`
}

func (b *BitstringLiteral) expressionNode() {}
func (b *BitstringLiteral) String() string  { return "Bitstring: " + b.Value }

// Represents a time value with units (e.g. `0110`)
type TimingLiteral struct {
	BaseNode
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

func (t *TimingLiteral) expressionNode() {}
func (t *TimingLiteral) String() string  { return fmt.Sprintf("Timing: %g%s", t.Value, t.Unit) }

// Represents a physical qubit identifier (e.g. `$0`)
type HardwareQubit struct {
	BaseNode
	Name string `json:"name"`
}

func (h *HardwareQubit) expressionNode() {}
func (h *HardwareQubit) String() string  { return "HardwareQubit: " + h.Name }

// --- Type System Nodes ---

// Represents a simple type (e.g. `int[32]`)
type ScalarType struct {
	BaseNode
	Name string     `json:"name"`
	Size Expression `json:"size,omitempty"`
}

func (st *ScalarType) typeNode()      {}
func (st *ScalarType) String() string { return "ScalarType: " + st.Name }

// Represents a `qubit` or `qubit[size]` type
type QubitType struct {
	BaseNode
	Size Expression `json:"size,omitempty"`
}

func (qt *QubitType) typeNode()      {}
func (qt *QubitType) String() string { return "QubitType" }

// Represents an `array[type, dims]` declaration
type ArrayType struct {
	BaseNode
	BaseType   TypeNode     `json:"base_type"`
	Dimensions []Expression `json:"dimensions"`
}

func (at *ArrayType) typeNode()      {}
func (at *ArrayType) String() string { return "ArrayType" }

// Represents a mutable or readonly array reference
type ArrayReferenceType struct {
	BaseNode
	IsMutable  bool         `json:"is_mutable"`
	BaseType   TypeNode     `json:"base_type"`
	Dimensions []Expression `json:"dimensions"`
}

func (art *ArrayReferenceType) typeNode()      {}
func (art *ArrayReferenceType) String() string { return "ArrayReferenceType" }

// --- Component Nodes ---

// Represents a typed argument
type ArgumentDefinition struct {
	BaseNode
	Type TypeNode    `json:"type"`
	Name *Identifier `json:"name"`
}

func (ad *ArgumentDefinition) String() string { return "ArgumentDefinition: " + ad.Name.Name }

// Represents gate modifiers
type Modifier struct {
	BaseNode
	Type     string     `json:"type"`
	Argument Expression `json:"argument,omitempty"`
}

func (m *Modifier) String() string { return "Modifier: " + m.Type }

// Represents a size in brackets
type Designator struct {
	BaseNode
	Expression Expression `json:"expression"`
}

func (d *Designator) expressionNode() {}
func (d *Designator) String() string  { return "Designator" }

// Represents an access operator `[...]`, which can contain multiple expressions/ranges
type IndexOperator struct {
	BaseNode
	Expressions []Expression `json:"expressions"`
}

func (io *IndexOperator) expressionNode() {}
func (io *IndexOperator) String() string  { return "IndexOperator" }

// Represents a slice
type RangeExpression struct {
	BaseNode
	Start Expression `json:"start,omitempty"`
	Step  Expression `json:"step,omitempty"`
	End   Expression `json:"end,omitempty"`
}

func (re *RangeExpression) expressionNode() {}
func (re *RangeExpression) String() string  { return "RangeExpression" }

// Represents the `-> type` part of a subroutine definition
type ReturnSignature struct {
	BaseNode
	Type TypeNode `json:"type"`
}

func (rs *ReturnSignature) String() string { return "ReturnSignature" }

// --- Composite Expressions ---

// Represents operations with two operands
type BinaryExpression struct {
	BaseNode
	Left     Expression `json:"left"`
	Operator string     `json:"operator"`
	Right    Expression `json:"right"`
}

func (b *BinaryExpression) expressionNode() {}
func (b *BinaryExpression) String() string  { return "BinaryExpression: " + b.Operator }

// Represents operations with one operand
type UnaryExpression struct {
	BaseNode
	Operator string     `json:"operator"`
	Operand  Expression `json:"operand"`
}

func (u *UnaryExpression) expressionNode() {}
func (u *UnaryExpression) String() string  { return "UnaryExpression: " + u.Operator }

// Represents a type cast
type CastExpression struct {
	BaseNode
	Type       TypeNode   `json:"type"`
	Expression Expression `json:"expression"`
}

func (ce *CastExpression) expressionNode() {}
func (ce *CastExpression) String() string  { return "CastExpression" }

// Represents indexing into a collection
type IndexExpression struct {
	BaseNode
	Collection Expression    `json:"collection"`
	Index      IndexOperator `json:"index"`
}

func (ie *IndexExpression) expressionNode() {}
func (ie *IndexExpression) String() string  { return "IndexExpression" }

// Represents a call to a `def` or `extern` subroutine
type FunctionCall struct {
	BaseNode
	Name      *Identifier  `json:"name"`
	Arguments []Expression `json:"arguments"`
}

func (fc *FunctionCall) expressionNode() {}
func (fc *FunctionCall) String() string  { return "FunctionCall: " + fc.Name.Name }

// Represents a `durationof(scope)` expression
type DurationofExpression struct {
	BaseNode
	Body *Scope `json:"body"`
}

func (de *DurationofExpression) expressionNode() {}
func (de *DurationofExpression) String() string  { return "DurationofExpression" }

// Represents an expression enclosed in parentheses
type ParenthesizedExpression struct {
	BaseNode
	Expression Expression `json:"expression"`
}

func (pe *ParenthesizedExpression) expressionNode() {}
func (pe *ParenthesizedExpression) String() string  { return "ParenthesizedExpression" }

// --- Special-Case Expressions ---

// Represents the right-hand side of a `let` statement
type AliasExpression struct {
	BaseNode
	Expressions []Expression `json:"expressions"`
}

func (ae *AliasExpression) expressionNode() {}
func (ae *AliasExpression) String() string  { return "AliasExpression" }

// Represents a `measure` operation when used as an expression
type MeasureExpression struct {
	BaseNode
	Operand Expression `json:"operand"`
}

func (me *MeasureExpression) expressionNode() {}
func (me *MeasureExpression) String() string  { return "MeasureExpression" }

// Represents an array
type ArrayLiteral struct {
	BaseNode
	Values []Expression `json:"values"`
}

func (al *ArrayLiteral) expressionNode() {}
func (al *ArrayLiteral) String() string  { return "ArrayLiteral" }

// Represents a set
type SetExpression struct {
	BaseNode
	Expressions []Expression `json:"expressions"`
}

func (se *SetExpression) expressionNode() {}
func (se *SetExpression) String() string  { return "SetExpression" }

// --- Declaration Statements ---

// Represents `qubit` or `qubit[size]` declarations
type QuantumDeclaration struct {
	BaseNode
	Type       *QubitType  `json:"type"`
	Identifier *Identifier `json:"identifier"`
}

func (qd *QuantumDeclaration) statementNode() {}
func (qd *QuantumDeclaration) String() string { return "QuantumDeclaration: " + qd.Identifier.Name }

// Represents declarations for classical types
type ClassicalDeclaration struct {
	BaseNode
	Type        TypeNode    `json:"type"`
	Identifier  *Identifier `json:"identifier"`
	Initializer Expression  `json:"initializer,omitempty"`
}

func (cd *ClassicalDeclaration) statementNode() {}
func (cd *ClassicalDeclaration) String() string { return "ClassicalDeclaration: " + cd.Identifier.Name }

// Represents an `input` or `output` declaration
type IoDeclarationStatement struct {
	BaseNode
	IsInput    bool        `json:"is_input"`
	Type       TypeNode    `json:"type"`
	Identifier *Identifier `json:"identifier"`
}

func (io *IoDeclarationStatement) statementNode() {}
func (io *IoDeclarationStatement) String() string {
	return "IoDeclarationStatement: " + io.Identifier.Name
}

// Represents a `const` declaration
type ConstDeclarationStatement struct {
	BaseNode
	Type       *ScalarType `json:"type"`
	Identifier *Identifier `json:"identifier"`
	Value      Expression  `json:"value"`
}

func (c *ConstDeclarationStatement) statementNode() {}
func (c *ConstDeclarationStatement) String() string {
	return "ConstDeclarationStatement: " + c.Identifier.Name
}

// Represents legacy `qreg` and `creg` declarations
type LegacyDeclarationStatement struct {
	BaseNode
	IsQreg     bool        `json:"is_qreg"` // If false, it's a creg
	Identifier *Identifier `json:"identifier"`
	Size       Expression  `json:"size,omitempty"`
}

func (osd *LegacyDeclarationStatement) statementNode() {}
func (osd *LegacyDeclarationStatement) String() string {
	return "LegacyDeclarationStatement: " + osd.Identifier.Name
}

// Represents a `let` binding
type AliasDeclarationStatement struct {
	BaseNode
	Identifier *Identifier `json:"identifier"`
	Value      Expression  `json:"value"`
}

func (a *AliasDeclarationStatement) statementNode() {}
func (a *AliasDeclarationStatement) String() string {
	return "AliasDeclarationStatement: " + a.Identifier.Name
}

// --- Quantum Instruction Statements ---

// Represents a gate operation on qubits
type GateCall struct {
	BaseNode
	Modifiers  []*Modifier  `json:"modifiers,omitempty"`
	Name       *Identifier  `json:"name"`
	Parameters []Expression `json:"parameters,omitempty"`
	Duration   Expression   `json:"duration,omitempty"`
	Qubits     []Expression `json:"qubits"`
}

func (gc *GateCall) statementNode() {}
func (gc *GateCall) String() string { return "GateCall: " + gc.Name.Name }

// Represents a `measure` statement
type Measurement struct {
	BaseNode
	Qubit  Expression `json:"qubit"`
	Target Expression `json:"target,omitempty"`
}

func (m *Measurement) statementNode() {}
func (m *Measurement) String() string { return "Measurement" }

// Represents a `reset` instruction
type ResetStatement struct {
	BaseNode
	Operand Expression `json:"operand"`
}

func (r *ResetStatement) statementNode() {}
func (r *ResetStatement) String() string { return "ResetStatement" }

// Represents a `barrier` instruction
type BarrierStatement struct {
	BaseNode
	Operands []Expression `json:"operands,omitempty"`
}

func (b *BarrierStatement) statementNode() {}
func (b *BarrierStatement) String() string { return "BarrierStatement" }

// Represents a `delay` instruction
type DelayStatement struct {
	BaseNode
	Duration Expression   `json:"duration"`
	Operands []Expression `json:"operands,omitempty"`
}

func (d *DelayStatement) statementNode() {}
func (d *DelayStatement) String() string { return "DelayStatement" }

// --- Control Flow Statements ---

// Represents an `if` block
type IfStatement struct {
	BaseNode
	Condition Expression `json:"condition"`
	ThenBody  *Scope     `json:"then_body"`
	ElseBody  *Scope     `json:"else_body,omitempty"`
}

func (i *IfStatement) statementNode() {}
func (i *IfStatement) String() string { return "IfStatement" }

// Represents a `for` loop
type ForStatement struct {
	BaseNode
	Type     *ScalarType `json:"type"`
	Variable *Identifier `json:"variable"`
	Iterable Expression  `json:"iterable"`
	Body     *Scope      `json:"body"`
}

func (f *ForStatement) statementNode() {}
func (f *ForStatement) String() string { return "ForStatement" }

// Represents a `while` loop
type WhileStatement struct {
	BaseNode
	Condition Expression `json:"condition"`
	Body      *Scope     `json:"body"`
}

func (w *WhileStatement) statementNode() {}
func (w *WhileStatement) String() string { return "WhileStatement" }

// Represents a `switch` block
type SwitchStatement struct {
	BaseNode
	Control Expression        `json:"control"`
	Cases   []*SwitchCaseItem `json:"cases"`
}

func (s *SwitchStatement) statementNode() {}
func (s *SwitchStatement) String() string { return "SwitchStatement" }

// Represents a single `case` or `default` block within a switch
type SwitchCaseItem struct {
	BaseNode
	Labels []Expression `json:"labels"` // Empty for `default` case
	Body   *Scope       `json:"body"`
}

func (sci *SwitchCaseItem) String() string { return "SwitchCaseItem" }

// Represents a `break` statement
type BreakStatement struct {
	BaseNode
}

func (b *BreakStatement) statementNode() {}
func (b *BreakStatement) String() string { return "BreakStatement" }

// Represents a `continue` statement
type ContinueStatement struct {
	BaseNode
}

func (c *ContinueStatement) statementNode() {}
func (c *ContinueStatement) String() string { return "ContinueStatement" }

// Represents an `end` statement
type EndStatement struct {
	BaseNode
}

func (e *EndStatement) statementNode() {}
func (e *EndStatement) String() string { return "EndStatement" }

// Represents a `return` statement
type ReturnStatement struct {
	BaseNode
	Value Expression `json:"value,omitempty"`
}

func (r *ReturnStatement) statementNode() {}
func (r *ReturnStatement) String() string { return "ReturnStatement" }

// --- Definition Statements ---

// Represents a `gate` definition block
type GateStatement struct {
	BaseNode
	Name       *Identifier   `json:"name"`
	Parameters []*Identifier `json:"parameters,omitempty"`
	Qubits     []*Identifier `json:"qubits"`
	Body       *Scope        `json:"body"`
}

func (g *GateStatement) statementNode() {}
func (g *GateStatement) String() string { return "GateStatement: " + g.Name.Name }

// Represents a `def` subroutine definition
type DefStatement struct {
	BaseNode
	Name       *Identifier           `json:"name"`
	Arguments  []*ArgumentDefinition `json:"arguments,omitempty"`
	ReturnType *ReturnSignature      `json:"return_type,omitempty"`
	Body       *Scope                `json:"body"`
}

func (d *DefStatement) statementNode() {}
func (d *DefStatement) String() string { return "DefStatement: " + d.Name.Name }

// Represents an `extern` function declaration
type ExternStatement struct {
	BaseNode
	Name       *Identifier           `json:"name"`
	Arguments  []*ArgumentDefinition `json:"arguments,omitempty"`
	ReturnType *ReturnSignature      `json:"return_type,omitempty"`
}

func (e *ExternStatement) statementNode() {}
func (e *ExternStatement) String() string { return "ExternStatement: " + e.Name.Name }

// --- Calibration & Directive Statements ---

// Represents a `cal` block
type CalStatement struct {
	BaseNode
	Body string `json:"body"` //  TODO : should probably handle this better later
}

func (c *CalStatement) statementNode() {}
func (c *CalStatement) String() string { return "CalStatement" }

// Represents a `defcal` definition
type DefcalStatement struct {
	BaseNode
	Target     *Identifier           `json:"target"`
	Arguments  []*ArgumentDefinition `json:"arguments,omitempty"`
	Operands   []*Identifier         `json:"operands"`
	ReturnType *ReturnSignature      `json:"return_type,omitempty"`
	Body       string                `json:"body"` //  TODO : should probably handle this better later
}

func (d *DefcalStatement) statementNode() {}
func (d *DefcalStatement) String() string { return "DefcalStatement: " + d.Target.Name }

// Include statement
type Include struct {
	BaseNode
	Path string `json:"path"`
}

func (i *Include) statementNode() {}
func (i *Include) String() string { return "Include: " + i.Path }

// Pragma statement
type Pragma struct {
	BaseNode
	Content string `json:"content"` // TODO : should probably handle this better later
}

func (p *Pragma) statementNode() {}
func (p *Pragma) String() string { return "Pragma" }

// Represents a `defcalgrammar` declaration
type CalibrationGrammarStatement struct {
	BaseNode
	Grammar string `json:"grammar"`
}

func (cgs *CalibrationGrammarStatement) statementNode() {}
func (cgs *CalibrationGrammarStatement) String() string { return "CalibrationGrammarStatement" }

// Represents a classical assignment
type AssignmentStatement struct {
	BaseNode
	LValue   Expression `json:"lvalue"`
	Operator string     `json:"operator"`
	RValue   Expression `json:"rvalue"`
}

func (as *AssignmentStatement) statementNode() {}
func (as *AssignmentStatement) String() string { return "AssignmentStatement" }

// Wrapper for when an expression is used as a statement
type ExpressionStatement struct {
	BaseNode
	Expression Expression `json:"expression"`
}

func (es *ExpressionStatement) statementNode() {}
func (es *ExpressionStatement) String() string { return "ExpressionStatement" }

// Represents a `box` block
type BoxStatement struct {
	BaseNode
	Duration Expression `json:"duration,omitempty"`
	Body     *Scope     `json:"body"`
}

func (b *BoxStatement) statementNode() {}
func (b *BoxStatement) String() string { return "BoxStatement" }

// Represents a `nop` instruction
type NopStatement struct {
	BaseNode
}

func (n *NopStatement) statementNode() {}
func (n *NopStatement) String() string { return "NopStatement" }
