This exercise uses [Methods](#/methods/methods) and [Pointer receivers](#/methods/pointer-receivers). It continues [Need For Speed](#/pointers-and-structs/need-for-speed). `fmt.Sprintf` returns formatted text as a string; [Printing with fmt](#/basics/printing) explains its verbs.

In this exercise you'll be organizing races between various types of remote controlled cars.
Each car has its own speed and battery drain characteristics.

Cars start with full (100%) batteries.
Each time you drive the car using the remote control, it covers the car's speed in meters and decreases the remaining battery percentage by its battery drain.

If a car's battery is below its battery drain percentage, you can't drive the car anymore.

The remote controlled car has a fancy LED display that shows two bits of information:

- The total distance it has driven, displayed as: `"Driven <METERS> meters"`.
- The remaining battery charge, displayed as: `"Battery at <PERCENTAGE>%"`.

Each race track has its own distance.
Cars are tested by checking if they can finish the track without running out of battery.

## 1. Drive the car

Implement the `Drive` method on the `Car` that updates the number of meters driven based on the car's speed, and reduces the battery according to the battery drainage:

```go
speed := 5
batteryDrain := 2
car := NewCar(speed, batteryDrain)
car.Drive()
// car is now Car{speed: 5, batteryDrain: 2, battery: 98, distance: 5}
```

Note: You should not try to drive the car if doing so will cause the car's battery to be below 0.

## 2. Display the distance driven

Implement a `DisplayDistance` method on `Car` to return the distance as displayed on the LED display as a `string`:

```go
speed := 5
batteryDrain := 2
car := NewCar(speed, batteryDrain)

fmt.Println(car.DisplayDistance())
// Output: "Driven 0 meters"
```

## 3. Display the battery percentage

Implement the `DisplayBattery` method on `Car` to return the battery percentage as displayed on the LED display as a `string`:

```go
speed := 5
batteryDrain := 2
car := NewCar(speed, batteryDrain)

fmt.Println(car.DisplayBattery())
// Output: "Battery at 100%"
```

## 4. Check if a remote control car can finish a race

To finish a race, a car has to be able to drive the race's distance.
This means not draining its battery before having crossed the finish line.
Implement the `CanFinish` method that takes a `trackDistance int` as its parameter and returns `true` if the car can finish the race; otherwise, return `false`:

```go
speed := 5
batteryDrain := 2
car := NewCar(speed, batteryDrain)

trackDistance := 100

car.CanFinish(trackDistance)
// => true
```

## Hints

### 1. Drive a car

- Create a [method][method] that has a receiver of type `*Car` and updates the `distance` and `battery` fields

### 2. Display the distance driven

- Create a [method][method] with a receiver of type `*Car`, like `Drive`: the methods of one type should [use the same kind of receiver](#/methods/choosing-a-value-or-pointer-receiver)
- Show the value of the _distance_ field

### 3. Display the battery percentage

- Create a [method][method] with a receiver of type `*Car`, like `Drive`: the methods of one type should [use the same kind of receiver](#/methods/choosing-a-value-or-pointer-receiver)
- Show the value of the _battery_ field

### 4. Check if a remote car can finish a race

- Work out how many more times the car can drive with the battery it has, and how far that takes it
- Consider what to do when the battery has been drained before reaching the finish line

[method]: https://tour.golang.org/methods/1
