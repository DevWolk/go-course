A shipment of emergency supplies has arrived, but there's a problem.
To protect from damage, the items — flashlights, first-aid kits, blankets — are packed inside boxes, and some of those boxes are nested several layers deep inside other boxes!

To be prepared for an emergency, everything must be easily accessible in one box.
Can you unpack all the supplies and place them into a single box, so they're ready when needed most?

Take a nested array of any depth and return a fully flattened array.

In Go, the input is an `any` holding a `[]any`, whose elements are numbers, `nil` or more `[]any` slices.
Leave the `nil` values out of the flattened slice.
When there is nothing left, return an empty slice, not `nil`.

## Example

input: `[1, [2, 6, null], [[null, [4]], 5]]`

output: `[1, 2, 6, 4, 5]`
