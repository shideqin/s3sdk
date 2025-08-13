package main

import (
	"fmt"

	v2 "s3sdk/pkg/client/v2"
	v4 "s3sdk/pkg/client/v4"
	storage "s3sdk/pkg/storage"
)

func main() {
	var s3 = GetClient("v2", "oss-cn-hangzhou.aliyuncs.com", "id", "secret")
	fmt.Println(s3)
}

// GetClient 获得存储客户端
func GetClient(version, host, accessKeyID, accessKeySecret string) storage.IClient {
	var client storage.IClient
	if version == "v4" {
		client = v4.New(host, accessKeyID, accessKeySecret)
	} else {
		client = v2.New(host, accessKeyID, accessKeySecret)
	}
	return client
}
