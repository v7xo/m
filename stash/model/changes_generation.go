package model

import "strconv"

type ChangesGeneration int64

func (v ChangesGeneration) IsValid() bool { return v > 0 }

func (v ChangesGeneration) String() string {
	if v.IsValid() {
		return strconv.FormatInt(int64(v), 10)
	}

	return "<invalid(" + strconv.FormatInt(int64(v), 10) + ")>"
}
