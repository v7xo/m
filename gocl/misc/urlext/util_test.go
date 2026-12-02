//go:build test_unit

package urlext_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/urlext"
	"rn.m.vo7.io/vo7io/m/gocl/thelper"
)

func Test_IsLocalFilePath(t *testing.T) {
	thelper.Pre(t)

	p, ok := urlext.IsLocalFile(hlpParseURL(t, "./file/file.txt"))
	require.Equal(t, "./file/file.txt", p)
	require.Equal(t, true, ok)

	p, ok = urlext.IsLocalFile(hlpParseURL(t, "file/file.txt"))
	require.Equal(t, "file/file.txt", p)
	require.Equal(t, true, ok)

	p, ok = urlext.IsLocalFile(hlpParseURL(t, "http://./file/file.txt"))
	require.Equal(t, "", p)
	require.Equal(t, false, ok)

	p, ok = urlext.IsLocalFile(hlpParseURL(t, "/./file/file.txt"))
	require.Equal(t, "/./file/file.txt", p)
	require.Equal(t, true, ok)

	p, ok = urlext.IsLocalFile(hlpParseURL(t, "file:///./file/file.txt"))
	require.Equal(t, "/./file/file.txt", p)
	require.Equal(t, true, ok)

	p, ok = urlext.IsLocalFile(hlpParseURL(t, "file:///file/file.txt"))
	require.Equal(t, "/file/file.txt", p)
	require.Equal(t, true, ok)

	p, ok = urlext.IsLocalFile(hlpParseURL(t, "file:////file/file.txt"))
	require.Equal(t, "//file/file.txt", p)
	require.Equal(t, true, ok)
}

func hlpParseURL(t *testing.T, val string) *url.URL {
	t.Helper()

	res, err := url.Parse(val)
	require.NoError(t, err)
	require.NotNil(t, res)

	return res
}
