Creating a zipper for a binary tree.

[Zippers][zipper] are a purely functional way of navigating within a data structure and manipulating it.
They essentially contain a data structure and a pointer into that data structure (called the focus).

In a binary tree the focus is one of the nodes. A zipper can move the focus to a child or back to the parent, read or change the node in focus, and give the whole tree back.

[zipper]: https://en.wikipedia.org/wiki/Zipper_%28data_structure%29

## Zipper Behavior

The Zipper provides a functional way to navigate a `Node` tree, a binary tree.
In Go its operations are `NewZipper` (focus on the root), `ToTree`, `Value`, `Left` and `Right` (move the focus to a child), `Up` (move it to the parent), `SetValue`, and `SetLeft` and `SetRight` (replace a subtree of the focus node).

All Zipper calls should return a _new_ Zipper object.
If the Zipper does not change values (i.e. no `Set*` method was called), the Zipper should use the same underlying tree.
When a `Set*` method is called, the new Zipper should have a new tree, leaving the original tree unchanged.

Zipper calls that change the focus to an invalid `Node` should return an error.

## Names the tests use

The test files are part of the same package and already declare `Node.String`, `TreeEqual`, `operation`, `want`. Give your own declarations other names, or the tests do not build.
