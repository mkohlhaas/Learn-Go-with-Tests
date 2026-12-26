package blogposts

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Post represents a post on a blog
type Post struct {
	Title       string
	Description string
	Tags        []string
	Body        string
}

const (
	titleSeparator       = "Title: "
	descriptionSeparator = "Description: "
	tagsSeparator        = "Tags: "
)

func newPost(postBody io.Reader) (Post, error) {
	scanner := bufio.NewScanner(postBody) // scans lines by default

	readMetaLine := func(separator string) string {
		scanner.Scan()                                       // read next line
		return strings.TrimPrefix(scanner.Text(), separator) // remove separator
	}

	return Post{
		Title:       readMetaLine(titleSeparator),
		Description: readMetaLine(descriptionSeparator),
		Tags:        strings.Split(readMetaLine(tagsSeparator), ", "),
		Body:        readBody(scanner),
	}, nil
}

func readBody(scanner *bufio.Scanner) string {
	// ignore a line ('---')
	scanner.Scan()

	var b strings.Builder

	// read all the remaining lines
	for scanner.Scan() {
		fmt.Fprintln(&b, scanner.Text())
	}

	return strings.TrimSuffix(b.String(), "\n")
}
