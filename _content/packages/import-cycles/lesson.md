Two packages cannot import each other, and neither can three in a circle. Go compiles and initializes a package only after the packages it imports ([Package initialization and init](#/packages/initialization)), so in a circle none could come first.

In this example `customer` needs `order`, because a customer has a list of past orders, and `order` needs `customer`, because the price depends on the customer's discount. The go command stops before it compiles anything:

```
package lesson
	imports lesson/cycle/customer from main.go
	imports lesson/cycle/order from customer.go
	imports lesson/cycle/customer from order.go: import cycle not allowed
```

Read it from the top: each line is one import, with the file that has it. The circle starts and ends with the same package, here `lesson/cycle/customer`. To break it, remove one of the imports in the circle.

## Ways out

First decide which package should not know about the other. Usually one of them is more basic: an order can exist without a list of customers. Then pick the first of these that fits:

- **Pass the value.** `Price` needs a number, not a customer. With `func (o Order) Price(discount int) int`, the caller writes `o.Price(ann.Discount())`, and `order` imports nothing.
- **Declare an interface where it is used.** If `Price` has to call methods, `order` declares an interface with only those methods. `customer.Customer` implements it without naming it ([Interfaces are implemented implicitly](#/interfaces/interfaces-are-implemented-implicitly)). The packages in `fixed/` do this.
- **Move the shared part into a third package.** If both packages need the same type or function, such as a `Money` type, put it in a package of its own that imports neither of them.
- **Merge the packages.** If two packages always change together and use each other everywhere, they are one package in two directories.

Do not copy a type into both packages to avoid the import: you would have to convert between the copies and keep them the same.

## In tests

A test file belongs to the package it tests, so its imports count too. If `b` imports `a`, a test in `package a` cannot import `b`:

```
package lesson/a
	imports lesson/b from a_test.go
	imports lesson/a from b.go: import cycle not allowed in test
```

Name the package of that test file `a_test` instead. It is then a separate package in the same directory, which may import both `a` and `b`, but sees only the exported names of `a`.

Run the example to see the error. Then change `cycle` to `fixed` in both imports of `main.go` and run it again.
