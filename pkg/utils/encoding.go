package utils

import (
	"encoding/base64"
	"encoding/hex"
)

// Base64Encode 将字节数组编码为 Base64 字符串
func Base64Encode(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

// Base64Decode 将 Base64 字符串解码为字节数组
func Base64Decode(encoded string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(encoded)
}

// HexEncode 将字节数组编码为十六进制字符串
func HexEncode(data []byte) string {
	return hex.EncodeToString(data)
}

// HexDecode 将十六进制字符串解码为字节数组
func HexDecode(encoded string) ([]byte, error) {
	return hex.DecodeString(encoded)
}
