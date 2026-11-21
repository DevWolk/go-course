In this exercise you'll use Go's concurrency features to parallelize a web crawler.

Modify the `Crawl` function to fetch URLs in parallel without fetching the same URL twice.

*Hint*: you can keep a cache of the URLs that have been fetched on a map, but maps alone are not
safe for concurrent use!

`Crawl` must not return before the pages it started fetching are done: each goroutine can report on a channel that the caller receives from. [Waiting for goroutines: sync.WaitGroup](#/concurrency-patterns/waitgroup) shows another way, later in the course.
