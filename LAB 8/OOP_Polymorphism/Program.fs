open System

[<AbstractClass>]
type Shape() =
    abstract member Area: unit -> float

type Circle(radius: float) =
    inherit Shape()

    override _.Area() = Math.PI * radius * radius

type Rectangle(width: float, height: float) =
    inherit Shape()

    override _.Area() = width * height

[<EntryPoint>]
let main _ =
    let shapes: Shape list =
        [ Circle(3.0) :> Shape
          Rectangle(4.0, 5.0) :> Shape ]

    printfn "Areas through the Shape base type:"

    for shape in shapes do
        printfn "%s area = %.2f" (shape.GetType().Name) (shape.Area())

    0
