Bessie the cow has wandered onto an alien spaceship.
Guess the secret door code to bring her home before the ship blasts off.

Implement the logic for a word-guessing game.

A player tries to solve a secret word by guessing individual letters.
They win if they reveal all the letters in the secret word.
They lose if they make ten incorrect guesses before revealing the word.

## Implementation

- `Guess` takes one letter. A letter that is not in the word is an incorrect guess, and so is a letter that was guessed before. Neither is an error: `Guess` returns an error only when the game is already over, with the text `cannot guess after the game is won` or `cannot guess after the game is lost`.
- `MaskedWord` returns the word with `_` in place of every letter that has not been guessed.
- `RemainingGuesses` returns how many more incorrect guesses the player can make without losing. It starts at 9; the guess after it reaches 0 loses the game if it is incorrect, and the number stays 0.
- `State` returns `"Ongoing"`, `"Win"` or `"Lose"`.
