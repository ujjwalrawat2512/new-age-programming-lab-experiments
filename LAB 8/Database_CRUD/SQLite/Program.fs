open Microsoft.Data.Sqlite

let executeNonQuery (connection: SqliteConnection) (sql: string) (parameters: (string * obj) list) =
    use command = connection.CreateCommand()
    command.CommandText <- sql

    for name, value in parameters do
        command.Parameters.AddWithValue(name, value) |> ignore

    command.ExecuteNonQuery() |> ignore

let printStudents label (connection: SqliteConnection) =
    printfn "%s" label

    use command = connection.CreateCommand()
    command.CommandText <- "SELECT Id, Name, Age FROM Students ORDER BY Id;"

    use reader = command.ExecuteReader()
    let mutable hasRow = reader.Read()

    if not hasRow then
        printfn "  (no students)"

    while hasRow do
        printfn
            "  Student: Id=%d, Name=%s, Age=%d"
            (reader.GetInt32(0))
            (reader.GetString(1))
            (reader.GetInt32(2))

        hasRow <- reader.Read()

[<EntryPoint>]
let main _ =
    use connection = new SqliteConnection("Data Source=:memory:")
    connection.Open()

    use createTable = connection.CreateCommand()
    createTable.CommandText <-
        "CREATE TABLE Students (Id INTEGER PRIMARY KEY AUTOINCREMENT, Name TEXT NOT NULL, Age INTEGER NOT NULL);"

    createTable.ExecuteNonQuery() |> ignore

    executeNonQuery
        connection
        "INSERT INTO Students (Name, Age) VALUES (@name, @age);"
        [ ("@name", box "Asha")
          ("@age", box 20) ]

    printStudents "After CREATE (INSERT):" connection
    printStudents "After READ:" connection

    executeNonQuery
        connection
        "UPDATE Students SET Age = @age WHERE Id = @id;"
        [ ("@age", box 21)
          ("@id", box 1) ]

    printStudents "After UPDATE:" connection

    executeNonQuery connection "DELETE FROM Students WHERE Id = @id;" [ ("@id", box 1) ]
    printStudents "After DELETE:" connection

    0
