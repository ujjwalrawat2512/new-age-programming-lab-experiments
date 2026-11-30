(import '(java.util ArrayList HashMap))

(println "Experiment 20: Java Interoperability")

;; Java static methods using dot notation
(println "\nJava static methods")
(println "Math/abs(-25):" (Math/abs -25))
(println "Math/pow(3, 2):" (Math/pow 3 2))
(println "System/currentTimeMillis:" (System/currentTimeMillis))

;; Create Java ArrayList object and invoke instance methods
(println "\nJava ArrayList")
(def java-list (new ArrayList))
(.add java-list "Clojure")
(.add java-list "Java")
(.add java-list "Interop")
(println "ArrayList:" java-list)
(println "Size:" (.size java-list))
(println "Element at index 1:" (.get java-list 1))

;; Create Java HashMap object and invoke instance methods
(println "\nJava HashMap")
(def java-map (HashMap.))
(.put java-map "name" "Ujjwal")
(.put java-map "course" "New Age Programming")
(println "HashMap:" java-map)
(println "Name:" (.get java-map "name"))
(println "Contains course key?" (.containsKey java-map "course"))

;; Clojure collection to Java collection
(println "\nClojure to Java collection")
(def clj-vector [10 20 30])
(def converted-list (ArrayList. clj-vector))
(println "Clojure vector:" clj-vector)
(println "Java ArrayList:" converted-list)
(println "Java ArrayList size:" (.size converted-list))

;; Java collection to Clojure collection
(println "\nJava to Clojure collection")
(println "Java ArrayList converted to Clojure vector:" (vec converted-list))
(println "Java HashMap converted to Clojure map:" (into {} java-map))
