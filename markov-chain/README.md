# Markov Chain Text Generator

This project implements a Markov Chain-based text generator that reads input text and generates random sequences of words based on word transitions found in the input.

## Features

- Generates random text using a Markov Chain algorithm.
- Supports setting the length of the prefix and the number of generated words.
- Can specify a starting prefix or use the first words from the input.
- Reads input from stdin and handles errors gracefully.

## Usage

### Build the Project
To build the project, run the following command:


go build -o markovchain .


### Run the Generator

You can run the program by providing input via stdin:


cat input.txt | ./markovchain -w <num_words> -l <prefix_length> -p "<starting_prefix>"


- `-w <num_words>`: Maximum number of words to generate (default: 100).
- `-l <prefix_length>`: Length of the prefix in words (default: 2).
- `-p "<starting_prefix>"`: Specify the starting prefix (default: first N words from the input).
- `--help`: Show usage information.

### Example


cat input.txt | ./markovchain -w 50 -l 3 -p "the quick brown"


This will generate up to 50 words, using a 3-word prefix starting with "the quick brown".

## Error Handling

- If no input is provided via stdin, the program will output an error and exit.
- Errors are also handled if the prefix length or number of words is out of valid range.

