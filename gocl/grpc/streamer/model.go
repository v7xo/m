package streamer

type IterKey struct {
	Err error
	// RespNum represents sequential number of response.
	//
	// Equal to -1 in case when not represents a response.
	RespNum int
}
