.PHONY: bin
bin: bin-asm
	go build -ldflags "-extldflags '-static' -s -w" -o matrix

.PHONY: bin-asm
bin-asm: 
	basename -s .asm bin/*.asm|xargs -IX nasm -f bin -o bin/X.bin bin/X.asm

.PHONY: clean
clean:
	rm bin/*.bin
	rm matrix

.PHONY: lint
lint:
	golangci-lint run
