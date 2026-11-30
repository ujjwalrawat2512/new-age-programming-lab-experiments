open System
open MongoDB.Bson
open MongoDB.Driver

let printStudents label (collection: IMongoCollection<BsonDocument>) =
    printfn "%s" label

    let students = collection.Find(FilterDefinition<BsonDocument>.Empty).ToList()

    if students.Count = 0 then
        printfn "  (no students)"
    else
        for student in students do
            printfn
                "  Student: Name=%s, Age=%d"
                (student.GetValue("name").AsString)
                (student.GetValue("age").AsInt32)

[<EntryPoint>]
let main _ =
    let configuredUri = Environment.GetEnvironmentVariable("MONGODB_URI")

    let connectionString =
        if String.IsNullOrWhiteSpace(configuredUri) then
            "mongodb://localhost:27017"
        else
            configuredUri

    try
        use client = new MongoClient(connectionString)
        let database = client.GetDatabase("lab8_crud_demo")
        let collectionName = "students_" + Guid.NewGuid().ToString("N")
        let collection = database.GetCollection<BsonDocument>(collectionName)

        let student = BsonDocument()
        student.Add("_id", BsonObjectId(ObjectId.GenerateNewId())) |> ignore
        student.Add("name", BsonString("Asha")) |> ignore
        student.Add("age", BsonInt32(20)) |> ignore

        collection.InsertOne(student)
        printStudents "After CREATE (INSERT):" collection
        printStudents "After READ:" collection

        let update = Builders<BsonDocument>.Update.Set("age", BsonInt32(21))
        collection.UpdateOne(FilterDefinition<BsonDocument>.Empty, update) |> ignore
        printStudents "After UPDATE:" collection

        collection.DeleteOne(FilterDefinition<BsonDocument>.Empty) |> ignore
        printStudents "After DELETE:" collection

        database.DropCollection(collectionName)
        0
    with :? MongoException as error ->
        eprintfn "MongoDB CRUD failed: %s" error.Message
        1
