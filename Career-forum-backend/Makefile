#Go项目编写Makefile,编译的时候把编译的规则和编译的顺序都编写成一个文件，不用每次手动敲一些编译的命令
#简化了项目变异的过程，把go中需要的命令，按照预期的顺序写到一个文件中，在终端中就需要执行一个命令make即可
#就会按照项目makefile的要求一项一项去执行
#比如直接在终端执行make run 直接就可以运行 makefile里面规定了每一次编译需要做的操作是什么，就不用每次在终端执行一个命令
#在终端执行make后所有的命令都能执行，比较方便

#生成一个虚拟的目标，按照生成目标的顺序进行执行
.PHONY: all build run gotool clean help

#生成可执行文件的文件名
BINARY="bluebell"
#
all: gotool build

build:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o ${BINARY}

run:
	@go run ./main.go conf/conf.yaml

gotool:
	go fmt ./
	go vet ./

clean:
	@if [ -f ${BINARY} ] ; then rm ${BINARY} ; fi

help:
	@echo "make - 格式化 Go 代码, 并编译生成二进制文件"
	@echo "make build - 编译 Go 代码, 生成二进制文件"
	@echo "make run - 直接运行 Go 代码"
	@echo "make clean - 移除二进制文件和 vim swap files"
	@echo "make gotool - 运行 Go 工具 'fmt' and 'vet'"
