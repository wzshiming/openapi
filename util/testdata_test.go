package util_test

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wzshiming/openapi/spec"
	"github.com/wzshiming/openapi/util"
)

// TestTestdata parses every document in testdata and checks that encoding it again
// keeps every field of the source document and is stable across round trips.
func TestTestdata(t *testing.T) {
	files, err := filepath.Glob("testdata/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no testdata")
	}
	for _, file := range files {
		file := file
		t.Run(filepath.Base(file), func(t *testing.T) {
			src, err := ioutil.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var api spec.OpenAPI
			err = util.Unmarshal(src, &api)
			if err != nil {
				t.Fatal(err)
			}
			out, err := json.Marshal(api)
			if err != nil {
				t.Fatal(err)
			}

			srcJSON, err := util.YAML2JSON(src)
			if err != nil {
				t.Fatal(err)
			}
			var want, got interface{}
			mustUnmarshal(t, srcJSON, &want)
			mustUnmarshal(t, out, &got)
			for _, diff := range missing("", want, got) {
				t.Error(diff)
			}

			var again spec.OpenAPI
			mustUnmarshal(t, out, &again)
			out2, err := json.Marshal(again)
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != string(out2) {
				t.Errorf("round trip is not stable:\n%s\n%s", out, out2)
			}
		})
	}
}

func mustUnmarshal(t *testing.T, data []byte, v interface{}) {
	t.Helper()
	err := json.Unmarshal(data, v)
	if err != nil {
		t.Fatalf("%v: %s", err, data)
	}
}

// missing reports every value of want that is not in got.
// got may have additional keys, and may omit false booleans and empty objects or arrays, which are defaults.
func missing(path string, want, got interface{}) []string {
	switch w := want.(type) {
	case map[string]interface{}:
		g, ok := got.(map[string]interface{})
		if !ok {
			if len(w) == 0 && got == nil {
				return nil
			}
			return []string{fmt.Sprintf("%s: want %v, got %v", path, want, got)}
		}
		var diffs []string
		for k, v := range w {
			gv, ok := g[k]
			if !ok {
				if isDefault(v) {
					continue
				}
				diffs = append(diffs, fmt.Sprintf("%s/%s: missing, want %v", path, k, v))
				continue
			}
			diffs = append(diffs, missing(path+"/"+k, v, gv)...)
		}
		return diffs
	case []interface{}:
		g, ok := got.([]interface{})
		if !ok || len(g) != len(w) {
			if len(w) == 0 && got == nil {
				return nil
			}
			return []string{fmt.Sprintf("%s: want %v, got %v", path, want, got)}
		}
		var diffs []string
		for i := range w {
			diffs = append(diffs, missing(fmt.Sprintf("%s/%d", path, i), w[i], g[i])...)
		}
		return diffs
	default:
		if !reflect.DeepEqual(want, got) {
			return []string{fmt.Sprintf("%s: want %#v, got %#v", path, want, got)}
		}
		return nil
	}
}

func isDefault(v interface{}) bool {
	switch v := v.(type) {
	case bool:
		return !v
	case map[string]interface{}:
		return len(v) == 0
	case []interface{}:
		return len(v) == 0
	}
	return false
}
