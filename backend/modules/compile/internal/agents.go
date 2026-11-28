// Package internal holds private planner, compiler, and editor agent definitions for modules/compile.
// TODO: implement planner, compiler, and editor agents and compile DAG orchestration.
package internal

type AgentRole string

const (
	RolePlanner  AgentRole = "planner"
	RoleCompiler AgentRole = "compiler"
	RoleEditor   AgentRole = "editor"
)
