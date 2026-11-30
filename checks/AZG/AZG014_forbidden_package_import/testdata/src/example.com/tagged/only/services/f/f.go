// Package f imports heavy in a file only built with the tag, which the test reads the report for by hand: a file left out of the build cannot
// hold what a report should say.
package f

func F() { start() }
