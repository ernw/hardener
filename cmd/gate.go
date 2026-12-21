package cmd

// GateError marks a run that completed but violated a --fail-on gate. It
// exits with code 2 and its own message instead of the generic error path,
// so a pipeline can tell "the system is not compliant" from "hardener broke".
type GateError struct {
	Message string
}

func (g *GateError) Error() string { return g.Message }
