## PlusMinus

complete a function called plus minus `PlusMinus(n int)`. In this challenge a number 'n' is provided, which can be more than 1 difgit long and you must determine whether using a combination of '+' and '-' operations on each of the numbers there exists a combination where a sequence of addition and subtraction will result in the sum being zero.

The function must return the sequence of operations that will result in a zero sum. It should return "not possible" if no sequence in found.

I.e. 4233 could have 4+2-3-3= 0. The function would return `+--` as the result.

If there is more than one solution, the solution with the most `-` operations must be submitted.
