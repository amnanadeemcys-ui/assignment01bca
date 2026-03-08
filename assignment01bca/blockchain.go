package assignment01bca

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"
)

type Block struct {
	Index        int
	Timestamp    string
	Transaction  string
	Nonce        int
	PreviousHash string
	Hash         string
}

type Blockchain struct {
	Blocks []Block
}

func CalculateHash(stringToHash string) string {
	hash := sha256.Sum256([]byte(stringToHash))
	return hex.EncodeToString(hash[:])
}

func NewBlock(transaction string, nonce int, previousHash string, index int) Block {

	timestamp := time.Now().String()

	data := transaction + strconv.Itoa(nonce) + previousHash + strconv.Itoa(index) + timestamp

	hash := CalculateHash(data)

	block := Block{
		Index:        index,
		Timestamp:    timestamp,
		Transaction:  transaction,
		Nonce:        nonce,
		PreviousHash: previousHash,
		Hash:         hash,
	}

	return block
}

func (bc *Blockchain) AddBlock(transaction string, nonce int) {

	prevBlock := bc.Blocks[len(bc.Blocks)-1]

	newBlock := NewBlock(transaction, nonce, prevBlock.Hash, prevBlock.Index+1)

	bc.Blocks = append(bc.Blocks, newBlock)
}

func (bc *Blockchain) ListBlocks() {

	fmt.Println("--------------- Blockchain ---------------")

	for _, block := range bc.Blocks {

		fmt.Println("Index:", block.Index)
		fmt.Println("Timestamp:", block.Timestamp)
		fmt.Println("Transaction:", block.Transaction)
		fmt.Println("Nonce:", block.Nonce)
		fmt.Println("Previous Hash:", block.PreviousHash)
		fmt.Println("Hash:", block.Hash)

		fmt.Println("------------------------------------------")
	}
}

func (bc *Blockchain) ChangeBlock(index int, newTransaction string) {

	bc.Blocks[index].Transaction = newTransaction

	fmt.Println("Block", index, "transaction changed!")
}

func (bc *Blockchain) VerifyChain() bool {

	for i := 1; i < len(bc.Blocks); i++ {

		current := bc.Blocks[i]
		previous := bc.Blocks[i-1]

		data := current.Transaction +
			strconv.Itoa(current.Nonce) +
			current.PreviousHash +
			strconv.Itoa(current.Index) +
			current.Timestamp

		calculatedHash := CalculateHash(data)

		if current.Hash != calculatedHash {

			fmt.Println("Block", i, "hash mismatch!")
			return false
		}

		if current.PreviousHash != previous.Hash {

			fmt.Println("Block", i, "previous hash mismatch!")
			return false
		}
	}

	fmt.Println("Blockchain is valid.")
	return true
}

func CreateGenesisBlock() Block {

	transaction := "Genesis Block - 22i-1593"
	nonce := 22

	return NewBlock(transaction, nonce, "0", 0)
}
