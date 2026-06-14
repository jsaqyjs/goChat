用 protobuf 传输，生成.go代码命令
protoc --proto_path=. --proto_path=D:\protoc\include --go_out=. --go-grpc_out=. --go_opt=module=goChat --go-grpc_opt=module=goChat pkg/protocol/proto/conn.proto
