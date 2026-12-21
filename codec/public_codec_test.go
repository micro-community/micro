package codec_test

import (
	"testing"

	"github.com/micro-community/micro/v3/codec/bytes"
	"github.com/micro-community/micro/v3/codec/json"
)

func TestPublicBytesMarshaler(t *testing.T) {
	m := bytes.Marshaler{}
	input := []byte("public")
	data, err := m.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	var output []byte
	if err := m.Unmarshal(data, &output); err != nil {
		t.Fatal(err)
	}
	if string(output) != "public" {
		t.Fatalf("output = %q", output)
	}
}

func TestPublicJSONMarshaler(t *testing.T) {
	m := json.Marshaler{}
	data, err := m.Marshal(map[string]string{"hello": "v6"})
	if err != nil {
		t.Fatal(err)
	}
	var output map[string]string
	if err := m.Unmarshal(data, &output); err != nil {
		t.Fatal(err)
	}
	if output["hello"] != "v6" {
		t.Fatalf("output = %+v", output)
	}
}
