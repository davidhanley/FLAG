(ns lispbench)

;; Keep these bodies aligned with examples/lispbench/work.flag.

(defn athlete [i]
  {:name (str "A" (mod i 50))
   :age  (+ 20 (mod i 40))
   :sex  (if (even? i) :male :female)
   :points i})

(defn athletes [n]
  (map athlete (range n)))

(defn loop-sum [n]
  (loop [i 0 acc 0]
    (if (>= i n)
      acc
      (recur (inc i) (+ acc i)))))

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

(defn group-by-unique [n]
  (count (group-by (fn [i] (str i)) (range n))))

(defn map-literal [n]
  (loop [i 0 acc 0]
    (if (>= i n)
      acc
      (recur (inc i)
             (+ acc (if (:name {:name "A0" :age i :sex :male :points i}) 1 0))))))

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
        sex :male]
    (loop [i 0 acc 0]
      (if (>= i n)
        acc
        (recur (inc i) (+ acc (sex m)))))))

(defn nth-loop [n]
  (let [xs [10 20 30]]
    (loop [i 0 acc 0]
      (if (>= i n)
        acc
        (recur (inc i) (+ acc (nth xs 1)))))))

(defn mod-loop [n]
  (loop [i 0 acc 0]
    (if (>= i n)
      acc
      (recur (inc i) (+ acc (mod i 2))))))

(defn sorted-map-assoc [n]
  (loop [i 0 m (sorted-map)]
    (if (>= i n)
      (count m)
      (recur (inc i) (assoc m i i)))))

(defn sorted-set-conj [n]
  (loop [i 0 s (sorted-set)]
    (if (>= i n)
      (count s)
      (recur (inc i) (conj s i)))))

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
    (if (empty? xs)
      0
      (count
       (loop [more (next xs)
              group (transient [(first xs)])
              acc (transient [])]
         (if (or (nil? more) (empty? more))
           (persistent! (conj! acc (persistent! group)))
           (let [x (first more)
                 prev (nth group (dec (count group)))]
             (if (<= (- (:age x) (:age prev)) 1)
               (recur (next more) (conj! group x) acc)
               (recur (next more)
                      (transient [x])
                      (conj! acc (persistent! group)))))))))))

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

(def fractions
  (map (fn [x] (/ 5 (+ 5 x))) (range)))

(defn get-scores-list [base]
  (map (fn [f] (* f base)) fractions))

(defn add-scores-and-rank [athletes header]
  (map (fn [a s r]
         (assoc a :header header :points-scored s :overall-rank (inc r)))
       athletes
       (get-scores-list (:race-points header))
       (range)))

(defn partition-when
  [should-continue? coll]
  (if (seq coll)
    (loop [xs (next coll)
           group (transient [(first coll)])
           acc (transient [])]
      (if (or (nil? xs) (empty? xs))
        (persistent! (conj! acc (persistent! group)))
        (let [x (first xs)
              prev (nth group (dec (count group)))]
          (if (should-continue? prev x)
            (recur (next xs) (conj! group x) acc)
            (recur (next xs)
                   (transient [x])
                   (conj! acc (persistent! group)))))))
    []))

(defn ages-compatible? [athlete1 athlete2]
  (let [age1 (:age athlete1)
        age2 (:age athlete2)]
    (or (nil? age1)
        (nil? age2)
        (<= (let [d (- age1 age2)] (if (neg? d) (- 0 d) d)) 1))))

(defn partition-athlete [ath-list]
  (partition-when ages-compatible? (sort-by :age ath-list)))

(defn create-athlete-row [races num-races-to-count]
  (merge (select-keys (first races) [:name :sex :foreign])
         {:total (reduce + (map :points-scored (take num-races-to-count races)))
          :age   (let [ages (keep :age races)]
                   (when (seq ages) (apply max ages)))
          :events races}))

(defn distinct-by-race-max-points [results]
  (->> results
       (group-by (fn [result] (:race-name (:header result))))
       (map (fn [g] (apply max-key :points-scored (val g))))
       (sort-by :points-scored >)))

(defn compute-sex-results [races sex category-rules]
  (let [include-foreign? (:include-foreign? category-rules)
        min-race-points (:min-race-points category-rules)
        races-to-count (:races-to-count category-rules)]
    (->> races
         (mapcat (fn [race]
                   (let [header (:header race)
                         points (:race-points header)]
                     (when (>= points min-race-points)
                       (let [race-athletes (->> (sex race)
                                                (filter (fn [a]
                                                          (or include-foreign?
                                                              (not (:foreign a))))))]
                         (add-scores-and-rank race-athletes header))))))
         (group-by :name)
         (mapcat rest)
         (mapcat partition-athlete)
         (map distinct-by-race-max-points)
         (map (fn [rs] (create-athlete-row rs races-to-count)))
         (vec))))

(defn add-row-ranks [sorted-athletes]
  (let [c1 "#d8dbff"
        c2 "#fdf4f8"]
    (loop [xs sorted-athletes
           i 1
           prev-total nil
           prev-index 1
           color c2
           acc (transient [])]
      (if (empty? xs)
        (persistent! acc)
        (let [ath (first xs)
              total (:total ath)
              same? (= total prev-total)
              idx (if same? prev-index i)
              col (if same? color (if (= color c1) c2 c1))
              row (assoc ath :index idx :color col)]
          (recur (rest xs) (inc i) total idx col (conj! acc row)))))))

(defn make-frs-races [n]
  (if (<= n 0)
    []
    (let [n-races 20
        per (max 1 (quot n n-races))]
    (map (fn [r]
           (let [xs (map (fn [i]
                           (let [id (+ i (* r per))]
                             {:name (str "A" (mod id 50))
                              :age (when (not (zero? (mod id 23)))
                                     (+ 20 (mod id 40)))
                              :sex (nth [:male :female :non-binary] (mod id 3))
                              :foreign (zero? (mod id 17))}))
                         (range per))
                 header {:race-name (str "R" r)
                         :race-points (if (zero? (mod r 3)) 200 100)}]
             {:header header
              :male (filter (fn [a] (= :male (:sex a))) xs)
              :female (filter (fn [a] (= :female (:sex a))) xs)
              :non-binary (filter (fn [a] (= :non-binary (:sex a))) xs)
              :all xs}))
         (range n-races)))))

(def frs-categories
  {:all {:include-foreign? true :min-race-points 0 :races-to-count 5}
   :us-only {:include-foreign? false :min-race-points 0 :races-to-count 5}
   :cup-championship {:include-foreign? false :min-race-points 150 :races-to-count 3}})

(defn frs-partition-athlete [n]
  (count (mapcat partition-athlete (mapcat rest (group-by :name (athletes n))))))

(defn frs-distinct-race [n]
  (count (distinct-by-race-max-points (vec (scored-athletes n)))))

(defn frs-create-row [n]
  (:total (create-athlete-row (vec (scored-athletes n)) 5)))

(defn frs-add-row-ranks [n]
  (count (add-row-ranks (sort-by :total >
                                 (map (fn [a] {:name (:name a) :total (:points a)})
                                      (athletes n))))))

(defn frs-compute-sex [n]
  (count (compute-sex-results (make-frs-races n) :all (:all frs-categories))))

(defn frs-overall-12 [n]
  (let [races (make-frs-races n)]
    (reduce +
            (map (fn [rules]
                   (reduce + (map (fn [sex]
                                    (count (compute-sex-results races sex rules)))
                                  [:male :female :non-binary :all])))
                 [(:all frs-categories)
                  (:us-only frs-categories)
                  (:cup-championship frs-categories)]))))

(defn run-bench [name f]
  (f)
  (let [t0 (System/nanoTime)
        checksum (f)
        t1 (System/nanoTime)]
    (println (str "BENCH " name " " (- t1 t0) " " checksum))))

(defn -main [& _]
  (run-bench "loop-sum" (fn [] (loop-sum 200000)))
  (run-bench "eager-range-sum" (fn [] (eager-range-sum 20000)))
  (run-bench "lazy-range-sum" (fn [] (lazy-range-sum 4000)))
  (run-bench "lazy-map-inc" (fn [] (lazy-map-inc 4000)))
  (run-bench "ratio-scores" (fn [] (ratio-scores 1500)))
  (run-bench "keyword-gets" (fn [] (keyword-gets 200000)))
  (run-bench "nested-keyword" (fn [] (nested-keyword 200000)))
  (run-bench "assoc-scores" (fn [] (assoc-scores 4000)))
  (run-bench "group-by-name" (fn [] (group-by-name 4000)))
  (run-bench "group-by-unique" (fn [] (group-by-unique 8000)))
  (run-bench "map-literal" (fn [] (map-literal 80000)))
  (run-bench "mapcat-filter" (fn [] (mapcat-filter 4000)))
  (run-bench "sort-by-points" (fn [] (sort-by-points 4000)))
  (run-bench "juxt-keys" (fn [] (juxt-keys 4000)))
  (run-bench "string-pipeline" (fn [] (string-pipeline 20000)))
  (run-bench "apply-max" (fn [] (apply-max 20000)))
  (run-bench "frs-score-shape" (fn [] (frs-score-shape 1500)))
  (run-bench "keyword-call" (fn [] (keyword-call 200000)))
  (run-bench "nth-loop" (fn [] (nth-loop 200000)))
  (run-bench "mod-loop" (fn [] (mod-loop 200000)))
  (run-bench "sorted-map-assoc" (fn [] (sorted-map-assoc 4000)))
  (run-bench "sorted-set-conj" (fn [] (sorted-set-conj 4000)))
  (run-bench "group-by-nested" (fn [] (group-by-nested 4000)))
  (run-bench "sort-by-desc" (fn [] (sort-by-desc 4000)))
  (run-bench "max-key-groups" (fn [] (max-key-groups 4000)))
  (run-bench "athlete-row" (fn [] (athlete-row 4000)))
  (run-bench "group-by-vals" (fn [] (group-by-vals 4000)))
  (run-bench "partition-ages" (fn [] (partition-ages 4000)))
  (run-bench "array-conj-grow" (fn [] (array-conj-grow 8000)))
  (run-bench "str-nested-maps" (fn [] (str-nested-maps 400)))
  (run-bench "frs-sex-results" (fn [] (frs-sex-results 1500)))
  (run-bench "frs-partition-athlete" (fn [] (frs-partition-athlete 4000)))
  (run-bench "frs-distinct-race" (fn [] (frs-distinct-race 4000)))
  (run-bench "frs-create-row" (fn [] (frs-create-row 4000)))
  (run-bench "frs-add-row-ranks" (fn [] (frs-add-row-ranks 4000)))
  (run-bench "frs-compute-sex" (fn [] (frs-compute-sex 1500)))
  (run-bench "frs-overall-12" (fn [] (frs-overall-12 800))))

(-main)
