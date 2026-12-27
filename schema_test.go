package file

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesAPathAndWhatItIs(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{"#FileCheck": {
		`{"path":"/etc/hosts"}`:                                                                      true,
		`{"path":"${HOME}/x","present":false}`:                                                       true,
		`{"path":"/a","present":false,"content":{"equals":"b"}}`:                                     false,
		`{"path":"/a","present":false,"mode":"0644"}`:                                                false,
		`{"path":"/a","present":false,"owner":"root"}`:                                               false,
		`{"path":"/a","present":false,"group_of":"root"}`:                                            false,
		`{"path":"/a","present":false,"sha256":{"equals":"abc"}}`:                                    false,
		`{"path":"/a","present":false,"size":{"gt":0}}`:                                              false,
		`{"path":"/a","present":false,"link_target":{"equals":"/b"}}`:                                false,
		`{"path":"/a","present":false,"filetype":"file"}`:                                            false,
		`{"path":"/a","mode":"0644","owner":"root","group_of":"root","filetype":"file"}`:             true,
		`{"path":"/a","filetype":"symlink","link_target":{"contains":"b"}}`:                          true,
		`{"path":"/a","filetype":"directory"}`:                                                       true,
		`{"path":"/a","content":{"not":{"contains":"b"}},"size":{"gt":0},"sha256":{"equals":"abc"}}`: true,
		`{"path":"/a","filetype":"socket"}`:                                                          false,
		`{"path":"/a","filetype":""}`:                                                                false,
		`{"path":"/a","mode":"644"}`:                                                                 false,
		`{"path":"/a","mode":"04755"}`:                                                               false,
		`{"path":"/a","content":"b"}`:                                                                false,
		`{"path":"/a","size":0}`:                                                                     false,
		`{"path":"a"}`:                                                                               false,
		`{"mode":"0644"}`:                                                                            false,
		`"/etc/hosts"`:                                                                               false,
		`{"path":"/a","present":"yes"}`:                                                              false,
		`{"path":"/a","exists":true}`:                                                                false,
		`{"path":"/a","phase":"ready"}`:                                                              false,
		`{"file":{"path":"/a"}}`:                                                                     false,
	}})
}
