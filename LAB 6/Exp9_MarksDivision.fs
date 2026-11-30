open System

let division percentage =
    match percentage with
    | p when p >= 60.0 -> "First Division"
    | p when p >= 50.0 -> "Second Division"
    | p when p >= 40.0 -> "Third Division"
    | _ -> "Fail"

let readMarks subject =
    printf $"Enter marks for subject {subject}: "
    float (Console.ReadLine())

[<EntryPoint>]
let main _ =
    let marks =
        [ for subject in 1..4 -> readMarks subject ]

    let total = marks |> List.sum
    let percentage = total / 4.0

    printfn ""
    printfn "Percentage: %.2f%%" percentage
    printfn "Division: %s" (division percentage)
    0
