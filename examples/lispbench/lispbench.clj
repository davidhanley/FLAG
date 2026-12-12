(ns lispbench)

;; Keep these bodies aligned with examples/lispbench/work.flag.

(defn athlete [i]
  {:name (str "A" (mod i 50))
   :age  (+ 20 (mod i 40))
   :sex  (if (even? i) :male :female)
   :points i})

(defn athletes [n]
  (map athlete (range n)))

(defn eager-range-sum [n]
  (reduce + 0 (range n)))

(defn lazy-range-sum [n]
  (reduce + 0 (take n (range))))

(defn lazy-map-inc [n]
  (reduce + 0 (take n (map inc (range)))))

(defn ratio-scores [n]
  (let [fractions (map (fn [x] (/ 5 (+ 5 x))) (range))
        scores (map (fn [f] (* f 100)) fractions)]
    (reduce + 0 (take n scores))))

(defn keyword-gets [n]
  (let [m {:name "ADA" :age 40 :sex :female}]
    (loop [i 0 acc 0]
      (if (>= i n)
        acc
        (recur (inc i) (+ acc (if (:name m) 1 0)))))))

(defn nested-keyword [n]
  (let [m {:header {:race-name "BOSTON" :race-points 100}}]
    (loop [i 0 acc 0]
      (if (>= i n)
        acc
        (recur (inc i)
               (+ acc (if (:race-name (:header m)) 1 0)))))))

(defn assoc-scores [n]
  (let [header {:race-name "X" :race-points 100}
        xs (athletes n)]
    (count (map (fn [a i]
                  (assoc a :header header :points-scored i :overall-rank (inc i)))
                xs
                (range n)))))

(defn group-by-name [n]
  (count (group-by :name (athletes n))))

(defn mapcat-filter [n]
  (let [xs (athletes n)]
    (count (mapcat (fn [sex]
                     (filter (fn [a] (= (:sex a) sex)) xs))
                   [:male :female]))))

(defn sort-by-points [n]
  (count (sort-by :points (athletes n))))

(defn juxt-keys [n]
  (count (group-by (juxt :name :age) (athletes n))))

(defn string-pipeline [n]
  (count (map (fn [s] (clojure.string/upper-case (clojure.string/trim s)))
              (repeat n "  ada  "))))

(defn apply-max [n]
  (apply max (range n)))

(defn frs-score-shape [n]
  (let [fractions (map (fn [x] (/ 5 (+ 5 x))) (range))
        scores (map (fn [f] (* f 100)) fractions)
        xs (athletes n)
        scored (map (fn [a s r]
                      (assoc a :points-scored s :overall-rank (inc r)))
                    xs
                    scores
                    (range))]
    (count (group-by :name scored))))

(defn scored-athlete [i]
  (assoc (athlete i)
         :header {:race-name (str "R" (mod i 20)) :race-points 100}
         :points-scored (mod i 17)
         :overall-rank (inc (mod i 30))))

(defn scored-athletes [n]
  (map scored-athlete (range n)))

(defn keyword-call [n]
  (let [m {:male 1 :female 2}
        ks [:male :female]]
    (loop [i 0 acc 0]
      (if (>= i n)
        acc
        (recur (inc i) (+ acc ((nth ks (mod i 2)) m)))))))

(defn group-by-nested [n]
  (count (group-by (fn [a] (:race-name (:header a))) (scored-athletes n))))

(defn sort-by-desc [n]
  (count (sort-by :points-scored > (scored-athletes n))))

(defn max-key-groups [n]
  (count (map (fn [g] (apply max-key :points-scored (val g)))
              (group-by (fn [a] (:race-name (:header a))) (scored-athletes n)))))

(defn athlete-row [n]
  (let [xs (vec (scored-athletes n))]
    (:total (merge (select-keys (first xs) [:name :sex])
                   {:total (reduce + (map :points-scored (take 5 xs)))
                    :age (apply max (keep :age xs))}))))

(defn group-by-vals [n]
  (count (mapcat rest (group-by :name (athletes n)))))

(defn partition-ages [n]
  (let [xs (sort-by :age (athletes n))]
    (count
     (reduce
      (fn [acc x]
        (if (or (empty? acc)
                (<= (- (:age x) (:age (last (last acc)))) 1))
          (update acc (dec (count acc)) conj x)
          (conj acc (vector x))))
      (vector (vector (first xs)))
      (next xs)))))

(defn array-conj-grow [n]
  (count (reduce conj [] (range n))))

(defn str-nested-maps [n]
  (let [s (str (vec (scored-athletes n)))]
    (if (pos? (count s)) n 0)))

(defn add-scores [athletes header]
  (map (fn [a s r]
         (assoc a :header header :points-scored s :overall-rank (inc r)))
       athletes
       (map (fn [x] (* 100 (/ 5 (+ 5 x)))) (range))
       (range)))

(defn frs-sex-results [n]
  (let [n-races 20
        per-race (max 1 (quot n n-races))
        races (map (fn [r]
                     (let [xs (map (fn [i] (athlete (+ i (* r per-race))))
                                   (range per-race))]
                       {:header {:race-name (str "R" r) :race-points 100}
                        :all xs}))
                   (range n-races))]
    (reduce +
            (map (fn [results]
                   (reduce + (map :points-scored (take 5 results))))
                 (->> races
                      (mapcat (fn [race] (add-scores (:all race) (:header race))))
                      (group-by :name)
                      (mapcat rest)
                      (map (fn [ath-list]
                             (->> ath-list
                                  (group-by (fn [a] (:race-name (:header a))))
                                  (map (fn [g] (apply max-key :points-scored (val g))))
                                  (sort-by :points-scored >)))))))))

(defn run-bench [name f]
  (f)
  (let [t0 (System/nanoTime)
        checksum (f)
        t1 (System/nanoTime)]
    (println (str "BENCH " name " " (- t1 t0) " " checksum))))

(defn -main [& _]
  (run-bench "eager-range-sum" (fn [] (eager-range-sum 20000)))
  (run-bench "lazy-range-sum" (fn [] (lazy-range-sum 4000)))
  (run-bench "lazy-map-inc" (fn [] (lazy-map-inc 4000)))
  (run-bench "ratio-scores" (fn [] (ratio-scores 1500)))
  (run-bench "keyword-gets" (fn [] (keyword-gets 200000)))
  (run-bench "nested-keyword" (fn [] (nested-keyword 200000)))
  (run-bench "assoc-scores" (fn [] (assoc-scores 4000)))
  (run-bench "group-by-name" (fn [] (group-by-name 4000)))
  (run-bench "mapcat-filter" (fn [] (mapcat-filter 4000)))
  (run-bench "sort-by-points" (fn [] (sort-by-points 4000)))
  (run-bench "juxt-keys" (fn [] (juxt-keys 4000)))
  (run-bench "string-pipeline" (fn [] (string-pipeline 20000)))
  (run-bench "apply-max" (fn [] (apply-max 20000)))
  (run-bench "frs-score-shape" (fn [] (frs-score-shape 1500)))
  (run-bench "keyword-call" (fn [] (keyword-call 200000)))
  (run-bench "group-by-nested" (fn [] (group-by-nested 4000)))
  (run-bench "sort-by-desc" (fn [] (sort-by-desc 4000)))
  (run-bench "max-key-groups" (fn [] (max-key-groups 4000)))
  (run-bench "athlete-row" (fn [] (athlete-row 4000)))
  (run-bench "group-by-vals" (fn [] (group-by-vals 4000)))
  (run-bench "partition-ages" (fn [] (partition-ages 4000)))
  (run-bench "array-conj-grow" (fn [] (array-conj-grow 8000)))
  (run-bench "str-nested-maps" (fn [] (str-nested-maps 400)))
  (run-bench "frs-sex-results" (fn [] (frs-sex-results 1500))))

(-main)
