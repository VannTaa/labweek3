/*Step 1:
• Create a Go program to compute the hash using the following algorithms:
• MD5,SHA1, SHA256,SHA512,SHA3
Step 2: The program should require two inputs from the user, both of which are strings.
• Example variables: Input1 and Input2.
Step 3:
• Take the two inputs from the user, then calculate their hash values using all the algorithms listed above.
• Use the output of each hash function to compare the results between OutputA (hash of Input1) and OutputB (hash of
Input2).
• Display whether they match or do not match for each hashing algorithm.
Pesuedocode:
• main() { proofMe(txt1,txt2)*/

package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
)
func main() {
	var input1, input2 string
	fmt.Printf("Enter first string:")
	fmt.Scanln(&input1)
	fmt.Printf("Enter second string:")
	fmt.Scanln(&input2)

	proofMe(input1, input2)
}
func proofMe(txt1, txt2 string) {
	hashAlgorithms := []struct {
		name string
		hashFunc func(data []byte) []byte
	}{
		{"Hash (MD5)", func(data []byte) []byte {
			h := md5.Sum(data)
			return h[:]
		}					},
		{"Hash (SHA1)", func(data []byte) []byte {
			h := sha1.Sum(data)
			return h[:]
		}},						
		{"Hash (SHA256)", func(data []byte) []byte {
			h := sha256.Sum256(data)
			return h[:]
		}},
		{"Hash (SHA512)", func(data []byte) []byte {
			h := sha512.Sum512(data)
			return h[:]
		}},
		{"Hash(SHA3)", func(data []byte) []byte {
			h := sha3.Sum256(data)
			return h[:]
		}},
	}

	for _, algo := range hashAlgorithms {
		outputA := algo.hashFunc([]byte(txt1))
		outputB := algo.hashFunc([]byte(txt2))

		fmt.Println(algo.name + ":")
		fmt.Printf("OutputA: %s\n", hex.EncodeToString(outputA))
		fmt.Printf("OutputB: %s\n", hex.EncodeToString(outputB))

		match := bytes.Equal(outputA,outputB)
		if match {
			fmt.Println("=> Match!")
		} else {
			fmt.Printf("=> NO MATCH!")
		}
		fmt.Println()
	}
}