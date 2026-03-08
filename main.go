package main

import (
	"assignment01bca_22i1593/assignment01bca"
	"fmt"
)

func main() {

	var blockchain assignment01bca.Blockchain

	genesis := assignment01bca.CreateGenesisBlock()

	blockchain.Blocks = append(blockchain.Blocks, genesis)

	blockchain.AddBlock("Alice pays Bob 10 coins", 101)
	blockchain.AddBlock("Charlie pays Dave 5 coins - 593", 202)
	blockchain.AddBlock("Eve pays Frank 2 coins", 303)

	fmt.Println("\nOriginal Blockchain:")
	blockchain.ListBlocks()

	fmt.Println("\nVerifying Blockchain:")
	blockchain.VerifyChain()

	fmt.Println("\nTampering with Block 1...")

	blockchain.ChangeBlock(1, "Alice pays Bob 1000 coins")

	fmt.Println("\nVerifying Blockchain After Tampering:")
	blockchain.VerifyChain()
}
