package blogposts_test

import (
	"reflect"
	"testing"
	"testing/fstest"

	blogposts "files"
)

func TestNewBlogPosts(t *testing.T) {
	const (
		Body1 = `Title: Post 1
Description: Description 1
Tags: tdd, go
---
Hello
World`
		Body2 = `Title: Post 2
Description: Description 2
Tags: rust, borrow-checker
---
B
L
M`
	)

	fs := fstest.MapFS{
		"hello-world1.md": {Data: []byte(Body1)},
		"hello-world2.md": {Data: []byte(Body2)},
	}

	posts, err := blogposts.NewPostsFromFS(fs)

	assertNoError(t, err)
	assertPostsLength(t, posts, fs)
	assertPost(t, posts[0], blogposts.Post{
		Title:       "Post 1",
		Description: "Description 1",
		Tags:        []string{"tdd", "go"},
		Body: `Hello
World`,
	})
	assertPost(t, posts[1], blogposts.Post{
		Title:       "Post 2",
		Description: "Description 2",
		Tags:        []string{"rust", "borrow-checker"},
		Body: `B
L
M`,
	})
}

func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func assertPostsLength(t *testing.T, posts []blogposts.Post, fs fstest.MapFS) {
	t.Helper()
	if len(posts) != len(fs) {
		t.Errorf("got %d posts, wanted %d posts", len(posts), len(fs))
	}
}

func assertPost(t *testing.T, got blogposts.Post, want blogposts.Post) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
