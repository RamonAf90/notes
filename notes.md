# Notes Tool

## Description

The `Notes Tool` is a command-line application that allows users to manage collections of short, single-line notes. Using this tool, you can create collections, add new notes, view existing notes, and delete notes as needed. Each collection is stored in a separate text file named after the collection, allowing data to persist between sessions.

## Usage

To use the application, run the following command in your terminal:

```bash
./notestool <collection_name>
```
## Parameters:

<collection_name>: The name of the note collection you want to create or access.
If no argument or an invalid argument is provided, the tool will display a help message.

## Examples
Creating or Accessing a Collection

To create or access a collection named `coding_ideas`:
```bash
$ ./notestool coding_ideas
Welcome to the notes tool!

Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.
```
Viewing Notes

Selecting option `1` will display all notes in the collection in order.

```bash
Notes:
001 - note 1
002 - note 2
```
Adding a Note

By choosing option `2` and entering the note text, a new note will be added to the collection.
```bash
Enter the note text:
Explore Go concurrency models
```
Deleting a Note

Choosing option `3` and entering the note number will remove the selected note from the collection.
```bash
Enter the number of note to remove or 0 to cancel:
2
```

## Data Storage

Notes are stored in text files named after each collection. For example, a collection called `coding_ideas` will be stored in a file named `coding_ideas.txt`. Each note is saved on a separate line, allowing data to persist across different runs of the tool.

## Features

- **Add Note**: Allows you to add a new note to the collection.
- **Delete Note**: Removes a specific note from the collection based on its index.
- **View Notes**: Displays all notes in the collection in ascending order.
- **Data Persistence**: Notes are saved to text files named after each collection, so data remains accessible across sessions.

## Packages

For this project, only the following packages are permitted:

- `bufio`
- `fmt`
- `os`
- `strconv`
- `strings`

This section highlights the main features and provides guidance on the allowed packages and licensing information.