let numbers1 = [1; 2; 3; 4; 5]
let numbers2 = [6; 7; 8; 9; 10]

printfn "Experiment 12: Higher-Order Functions"

printfn "\nList.map - square each element"
printfn "List 1: %A => %A" numbers1 (numbers1 |> List.map (fun x -> x * x))
printfn "List 2: %A => %A" numbers2 (numbers2 |> List.map (fun x -> x * x))

printfn "\nList.filter - retain even elements"
printfn "List 1: %A => %A" numbers1 (numbers1 |> List.filter (fun x -> x % 2 = 0))
printfn "List 2: %A => %A" numbers2 (numbers2 |> List.filter (fun x -> x % 2 = 0))

printfn "\nList.fold - find the sum of the elements"
printfn "List 1: %A => %d" numbers1 (numbers1 |> List.fold (fun sum x -> sum + x) 0)
printfn "List 2: %A => %d" numbers2 (numbers2 |> List.fold (fun sum x -> sum + x) 0)
