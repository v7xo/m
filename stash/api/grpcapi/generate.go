//go:build generate

package grpcapi

//go:generate protoc --proto_path=. --proto_path=../../../.pjcli/local/include --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative,require_unimplemented_servers=false --include_imports --descriptor_set_out=api.protoset api.proto
