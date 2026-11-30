;; 1. List
(println "1. List")
(def original-list '(1 2 3))
(def new-list (conj original-list 0))
(println "Original list:" original-list)
(println "New list:" new-list)
(println "First:" (first original-list))
(println "Rest:" (rest original-list))

;; 2. Vector
(println "\n2. Vector")
(def original-vector [10 20 30])
(def new-vector (conj original-vector 40))
(println "Original vector:" original-vector)
(println "New vector:" new-vector)
(println "Element at index 1:" (get new-vector 1))
(println "Count:" (count new-vector))

;; 3. Map
(println "\n3. Map")
(def original-map {:name "Aman" :age 20})
(def updated-map (assoc original-map :course "Clojure"))
(def removed-map (dissoc updated-map :age))
(println "Original map:" original-map)
(println "After assoc:" updated-map)
(println "After dissoc:" removed-map)
(println "Name:" (get updated-map :name))

;; 4. Set
(println "\n4. Set")
(def original-set #{:red :green})
(def added-set (conj original-set :blue))
(def removed-set (disj added-set :green))
(println "Original set:" original-set)
(println "After conj:" added-set)
(println "After disj:" removed-set)
(println "Contains :red?" (contains? removed-set :red))
