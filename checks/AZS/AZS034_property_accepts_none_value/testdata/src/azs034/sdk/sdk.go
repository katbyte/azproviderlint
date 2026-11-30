// Package sdk stands in for an API's generated constants.
package sdk

type ShutdownOnIdleMode string

const (
	ShutdownOnIdleModeNone        ShutdownOnIdleMode = "None"
	ShutdownOnIdleModeUserAbsence ShutdownOnIdleMode = "UserAbsence"
	ShutdownOnIdleModeLowUsage    ShutdownOnIdleMode = "LowUsage"
)

func PossibleValuesForShutdownOnIdleMode() []string { return nil }
