open System

let worker name delayMs work =
    async {
        printfn "[%O] %s: started (delay %d ms)" DateTime.Now.TimeOfDay name delayMs
        do! Async.Sleep delayMs
        let result = work ()
        printfn "[%O] %s: finished" DateTime.Now.TimeOfDay name
        return name, result
    }

let tasks =
    [| worker "Task 1" 700 (fun () -> "Downloaded user profiles")
       worker "Task 2" 300 (fun () -> "Generated report")
       worker "Task 3" 500 (fun () -> "Processed image batch") |]

printfn "Starting three asynchronous tasks..."

let results =
    tasks
    |> Async.Parallel
    |> Async.RunSynchronously

printfn "\nAll tasks completed. Collected results:"
for name, result in results do
    printfn "%s => %s" name result
