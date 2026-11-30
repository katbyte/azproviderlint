module example.com/own

go 1.22

require (
	example.com/heavy v0.0.0
	example.com/lib v0.0.0
)

replace (
	example.com/heavy => ./third/heavy
	example.com/lib => ./third/lib
)
