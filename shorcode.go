package main

import "math/rand/v2"

const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func GenerateShortCode(length uint) string {
	arr := make([]byte, length)
	for i := range arr {
		arr[i] = chars[rand.IntN(len(chars))]
	}
	return string(arr)
}
