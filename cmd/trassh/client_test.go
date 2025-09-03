package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
)

// gdlv possible bug, if rebuild inside the debugger for some reason when debugging
// test functions (have not tried with regular ones) the local variables values stop
// being updated

func getFuncName() string {
	pc := make([]uintptr, 15)
	n := runtime.Callers(2, pc)
	frames := runtime.CallersFrames(pc[:n])
	frame, _ := frames.Next()
	paths := strings.Split(frame.Function, "/")
	return paths[len(paths)-1]
}
func TestClientReadCRLF(t *testing.T) {
	var buffer []byte
	var err error
	env = TEST
	// testENV = RECORDING

	client := &Client{}
	target := &Client{}
	err = client.readCRLF()
	file := fmt.Sprintf("/home/marcig/personal/summer/trassh/tests_results/%s.json", getFuncName())

	if testENV == RECORDING {
		f, err := os.Create(file)
		if err != nil {
			t.Fatal(err.Error())
		}
		defer f.Close()
		b, err := json.Marshal(client)
		if err != nil {
			t.Fatal(err.Error())
		}
		f.Write(b)
		buffer, err = os.ReadFile(file)
	}

	buffer, err = os.ReadFile(file)
	err = json.Unmarshal(buffer, &target)

	if err != nil {
		t.Fatal(err.Error())
	}

	if *client != *target {
		t.Fatal(styleslog(ERROR, "client and target are not equal"))
		t.Fatal(styleslog(ERROR, "got:\n%v\n!=\nexpected:\n%v", client, target))
	}

}
