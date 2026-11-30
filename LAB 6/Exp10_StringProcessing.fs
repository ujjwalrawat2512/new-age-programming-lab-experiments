open System
open System.Text.RegularExpressions

let reverse (text: string) =
    text
    |> Seq.rev
    |> Seq.map string
    |> String.concat ""

let palindromeResult (text: string) =
    let normalized = text.ToLowerInvariant()
    let reversed = reverse normalized
    let status = if normalized = reversed then "Palindrome" else "Not a palindrome"

    printfn "\"%s\" -> Reversed: \"%s\", %s" text reversed status

let transform (text: string) =
    match text with
    | value when value |> Seq.forall Char.IsLetter ->
        value.ToUpperInvariant()
    | value when value |> Seq.forall Char.IsDigit ->
        value + value
    | value -> value

let emailPattern = @"^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$"

let validEmail (email: string) =
    Regex.IsMatch(email, emailPattern)

[<EntryPoint>]
let main _ =
    printfn "1. Reverse and Palindrome"
    [ "madam"; "hello"; "Level" ]
    |> List.iter palindromeResult

    printfn "\n2. String Transformation"
    [ "hello"; "12345"; "abc123" ]
    |> List.iter (fun text ->
        printfn "\"%s\" -> \"%s\"" text (transform text))

    printfn "\n3. Email Validation"
    [ "student@example.com"; "invalid-email"; "user.name@college.ac.in" ]
    |> List.iter (fun email ->
        let status = if validEmail email then "Valid" else "Invalid"
        printfn "\"%s\" -> %s" email status)

    0
