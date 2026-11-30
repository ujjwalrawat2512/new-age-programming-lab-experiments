open System

let isPrime number =
    let rec check divisor =
        if divisor * divisor > number then true
        elif number % divisor = 0 then false
        else check (divisor + 1)

    if number < 2 then false
    else check 2

[<EntryPoint>]
let main _ =
    let testValues = [ 2; 17; 20; 29; 1 ]

    testValues
    |> List.iter (fun number ->
        let result =
            if isPrime number then "Prime"
            else "Not Prime"

        printfn "%d -> %s" number result)

    0
