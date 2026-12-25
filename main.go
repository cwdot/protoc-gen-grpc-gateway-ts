package main

import (
	"io"
	"os"
	"strings"

	plugin "github.com/golang/protobuf/protoc-gen-go/plugin"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"google.golang.org/protobuf/proto"

	"github.com/cwdot/protoc-gen-grpc-gateway-ts/generator"
)

func decodeReq() *plugin.CodeGeneratorRequest {
	req := &plugin.CodeGeneratorRequest{}
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	err = proto.Unmarshal(data, req)
	if err != nil {
		panic(err)
	}
	return req
}

func encodeResponse(resp proto.Message) {
	data, err := proto.Marshal(resp)
	if err != nil {
		panic(err)
	}
	_, err = os.Stdout.Write(data)
	if err != nil {
		panic(err)
	}
}

func main() {
	req := decodeReq()
	paramsMap := getParamsMap(req)
	err := configureLogging(paramsMap)
	if err != nil {
		panic(err)
	}

	g, err := generator.New(paramsMap)
	if err != nil {
		panic(err)
	}

	log.Debug("Starts generating file request")
	resp, err := g.Generate(req)
	if err != nil {
		panic(err)
	}

	encodeResponse(resp)
	log.Debug("generation finished")
}

func configureLogging(paramsMap map[string]string) error {
	if paramsMap["logtostderr"] == "true" { // configure logging when it's in the options
		log.SetFormatter(&log.TextFormatter{
			DisableTimestamp: true,
		})
		log.SetOutput(os.Stderr)
		log.Debugf("Logging configured completed, logging has been enabled")
		levelStr := paramsMap["loglevel"]
		if levelStr != "" {
			level, err := log.ParseLevel(levelStr)
			if err != nil {
				return errors.Wrapf(err, "error parsing log level %s", levelStr)
			}

			log.SetLevel(level)
		} else {
			log.SetLevel(log.InfoLevel)
		}
	}

	return nil
}

func getParamsMap(req *plugin.CodeGeneratorRequest) map[string]string {
	paramsMap := make(map[string]string)
	params := req.GetParameter()

	for p := range strings.SplitSeq(params, ",") {
		if before, after, ok := strings.Cut(p, "="); !ok {
			paramsMap[p] = ""
		} else {
			paramsMap[before] = after
		}
	}

	return paramsMap
}
