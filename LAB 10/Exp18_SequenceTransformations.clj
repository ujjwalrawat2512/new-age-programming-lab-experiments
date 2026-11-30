(def numbers-1 [1 2 3 4 5 6])
(def numbers-2 [10 11 12 13 14 15])

(println "Experiment 18: Sequence Transformations")

(println "\nCollection 1:" numbers-1)
(println "Squares using map:" (map #(* % %) numbers-1))
(println "Even elements using filter:" (filter even? numbers-1))
(println "Sum using reduce:" (reduce + numbers-1))
(println "Maximum using reduce:" (reduce max numbers-1))
(println "First 4 elements using take:" (take 4 numbers-1))
(println "Elements after dropping 2:" (drop 2 numbers-1))

(println "\nCollection 2:" numbers-2)
(println "Squares using map:" (map #(* % %) numbers-2))
(println "Even elements using filter:" (filter even? numbers-2))
(println "Sum using reduce:" (reduce + numbers-2))
(println "Maximum using reduce:" (reduce max numbers-2))
(println "First 4 elements using take:" (take 4 numbers-2))
(println "Elements after dropping 3:" (drop 3 numbers-2))

;; Threading macro chain: filter evens, square them, take 3
(println "\nThreading macro using ->>:")
(println "Collection 1 result:" (->> numbers-1
                                     (filter even?)
                                     (map #(* % %))
                                     (take 3)))

;; Threading macro chain: drop first 2, filter evens, then sum
(println "Collection 2 result:" (->> numbers-2
                                     (drop 2)
                                     (filter even?)
                                     (reduce +)))
