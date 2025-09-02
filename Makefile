# github.com/Mariiel/classmoods/cmd/trassh
# for testing individual modules
# go test -run TestMyFunction ./...
compile:
	go build -o ./bin/trassh -gcflags='all=-N -l' ./cmd/trassh   2> ./errors.err
	
c:
	go build -o ./bin/trassh -gcflags='all=-N -l' ./cmd/trassh
	
run:
	./bin/trassh ./

compile_test:
	go test -v ./cmd/trassh 2> ./errors.err

test:
	go test -v ./cmd/trassh
	
test_f:
	go test -v -run $(FN) ./cmd/trassh

debug:debug
	env --chdir=./cmd/trassh gdlv debug
	
debugt:debugt
	env --chdir=./cmd/trassh gdlv test
	
debug_f:
	env --chdir=./cmd/trassh gdlv test -run $(FN)
	
	
# implement to gdlv debugging a specific test function
# debug_f:debug
# 	dlv test --build-flags='github.com/Mariiel/classmoods/cmd/google2' -- -test.run ^TestSiiaScrapper$
