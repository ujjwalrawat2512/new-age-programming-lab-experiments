(defn safe-arithmetic []
  (try
    (/ 10 0)
    (catch ArithmeticException e
      (println "ArithmeticException recovered:")
      (println "Message:" (ex-message e)))
    (finally
      (println "Arithmetic operation cleanup completed."))))

(defn safe-null-pointer []
  (try
    (let [value nil]
      (.toString value))
    (catch NullPointerException e
      (println "NullPointerException recovered:")
      (println "Message:" (ex-message e)))
    (finally
      (println "Null-pointer operation cleanup completed."))))

(defn raise-custom-exception [amount]
  (if (neg? amount)
    (throw (ex-info "Amount cannot be negative"
                    {:error-code :invalid-amount
                     :amount amount
                     :action "Enter a positive amount"}))
    (println "Valid amount:" amount)))

(defn safe-custom-exception [amount]
  (try
    (raise-custom-exception amount)
    (catch clojure.lang.ExceptionInfo e
      (println "Custom exception recovered:")
      (println "Message:" (ex-message e))
      (println "Data:" (ex-data e)))
    (finally
      (println "Custom exception cleanup completed."))))

(println "Experiment 23: Exception Handling")
(println "\n1. ArithmeticException")
(safe-arithmetic)

(println "\n2. NullPointerException")
(safe-null-pointer)

(println "\n3. Custom Exception")
(safe-custom-exception -100)

(println "\n4. Successful Custom Exception Case")
(safe-custom-exception 500)
