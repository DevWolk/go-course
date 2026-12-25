APIs that return many results usually send them a page at a time: the client asks for page 1, reads a flag or a link that says whether there is more, asks for page 2, and so on. Code that needs the results should not have to deal with pages. An iterator hides them: the loop sees one item after another, and the iterator requests the next page when the loop has used up the current one.

Requests can fail, so the iterator has to report errors as well. The common shape is an `iter.Seq2` whose second value is an `error`:

```go
for item, err := range All(fetch) {
	if err != nil {
		return err
	}
	// use item
}
```

This loop checks `err` on every step, the same way you check the error from a function call. Decide, and document, what the iterator does after an error. Here it yields the error once and stops, so the loop never has to guess whether more items can follow.

Stopping matters more than usual here, because each page is a network request. When the loop breaks, the iterator must not request another page. And it should not request a page before the loop needs it: if the loop stops on the last item of page 1, there is no reason to have fetched page 2.

An iterator built this way runs again from page 1 each time a loop ranges over it, because each call of the function starts a new walk. An iterator over something that cannot be restarted, such as a network stream, can be used only once; its documentation should say so.

## Your task

`FetchFunc` is one request: it takes a page number, counting from 1, and returns that page's items and whether a later page exists. Write `All`, which turns it into an `iter.Seq2[string, error]`:

1. Request page 1 when the loop asks for the first item, then yield the page's items in order. Request the next page only after the loop has taken every item of the current one and `more` was `true`. A page can be empty.
2. When `fetch` returns an error, yield `""` and the error wrapped with the page number (`page 2: ...`, so that `errors.Is` still finds the original), then stop, whatever the loop answers.
3. When `yield` returns `false`, return at once, without requesting more pages.
4. Start from page 1 in every loop, also when two loops range over the same iterator value.

The tests use a fake source that records the pages it was asked for, and they check that list along with the items and the error.

When the tests pass, press Run. The first loop fails on page 3 and prints the error; the second loop takes one item, so it requests only page 1.
