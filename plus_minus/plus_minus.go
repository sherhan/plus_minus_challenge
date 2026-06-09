package main

import (
	"fmt"
	"strconv"
)

func PlusMinus(n int) string {
	digits := getDigits(n)

	fmt.Println("digits: ", digits)

	root := createTree(digits, nil, "")

	// printTree(root)
	
	zeroSumOperationSequences := findZeroSums(root)
	fmt.Println("zeroSumOperationSequences: ", zeroSumOperationSequences)


	best_operation_sequence := findZeroSumWithMostMinusOperations(zeroSumOperationSequences)
	fmt.Println("best_operation_sequence: ", best_operation_sequence)

    if best_operation_sequence != "" {
		return best_operation_sequence
	} else {
		return "not possible"
	}
}

type Node struct {
	sum   int
	operation string
	Parent *Node
	Left  *Node
	Right *Node
}

// Return the digits of the number as an array of integers.
func getDigits(n int) []int {
	digits := strconv.Itoa(n)
	digitsInt := make([]int, len(digits))
	for i := 0; i < len(digits); i++ {
		digitsInt[i] = int(digits[i]-'0')
	}
	return digitsInt
}

// Create a tree of all possible operation sequences and their sums.
func createTree(digits []int, parent *Node, operation string) *Node {
	if len(digits) == 0 {
		return nil
	}

	if parent == nil {	
		root := &Node{sum: digits[0], operation: "", Parent: nil}
		root.Left = createTree(digits[1:], root, "+")
		root.Right = createTree(digits[1:], root, "-")
		return root
	} else {
		if operation == "+" {
			root := &Node{sum: parent.sum + digits[0], operation: appendChar(parent.operation, '+'), Parent: parent}
			root.Left = createTree(digits[1:], root, "+")
			root.Right = createTree(digits[1:], root, "-")
			return root
		} else if operation == "-" {
			root := &Node{sum: parent.sum - digits[0], operation: appendChar(parent.operation, '-'), Parent: parent}
			root.Left = createTree(digits[1:], root, "+")
			root.Right = createTree(digits[1:], root, "-")
			return root
		} else {
			return nil
		}
	}
}

// Find all zero sum nodes in the tree and return the operation sequences.
func findZeroSums(node *Node) []string {
	if node == nil {
		return nil
	}
	if node.Left == nil && node.Right == nil {
		printNode(node)
		if node.sum == 0 {
			return []string{node.operation}
		}
		return nil
	}
	var results []string
	results = append(results, findZeroSums(node.Left)...)
	results = append(results, findZeroSums(node.Right)...)
	return results
}

func findZeroSumWithMostMinusOperations(zeroSumOperationSequences []string) string {
	mostMinusOperations := 0
	best_operation_sequence := ""
	for _, operation := range zeroSumOperationSequences {
		if countMinusOperations(operation) > mostMinusOperations {
			mostMinusOperations = countMinusOperations(operation)
			best_operation_sequence = operation
		}
	}
	return best_operation_sequence
}

// UTILITY FUNCTIONS

// Append a character to a string.
func appendChar(s string, c rune) string {
	return s + string(c)
}

// Print the tree of all possible operation sequences and their sums.
func printTree(node *Node) {
	if node == nil {
		return
	}
	printNode(node)
	printTree(node.Left)
	printTree(node.Right)
}

func printNode(node *Node) {
	fmt.Println("node.operation: ", node.operation)
	fmt.Println("node.sum: ", node.sum)
	fmt.Println("node.Parent: ", node.Parent)
	fmt.Println("node.Left: ", node.Left)
	fmt.Println("node.Right: ", node.Right)
}

// Count the number of minus operations in a string.
func countMinusOperations(operation string) int {
	count := 0
	for _, c := range operation {
		if c == '-' {
			count++
		}
	}
	return count
}

// MAIN FUNCTION

func main() {
	PlusMinus(321632436)
}