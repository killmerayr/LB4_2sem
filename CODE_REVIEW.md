# CODE REVIEW - Лабораторная работа 4

Дата: 23 декабря 2025

---

## 📋 Оглавление

1. [Task 1: Примитивы синхронизации](#task-1-примитивы-синхронизации)
2. [Task 2: Многопоточная обработка данных](#task-2-многопоточная-обработка-данных)
3. [Task 3: Алгоритм банкира](#task-3-алгоритм-банкира)
4. [Как запускать](#как-запускать)

---

## TASK 1: Примитивы синхронизации

### 📌 Общее описание

**Файл:** `task1/main.cpp`

**Цель:** Бенчмарк и сравнение производительности 6 различных примитивов многопоточной синхронизации в C++20.

**Параметры:**
- Количество потоков: **8**
- Итерации на поток: **10,000**
- Всего операций: **80,000**

### 🔍 Подробный анализ каждого примитива

#### 1️⃣ MUTEX (Простая блокировка)

```cpp
class MutexTest {
    mutex m;
    int cnt = 0;
    
    void benchmark() {
        for (int j = 0; j < ITERATIONS; ++j) {
            { lock_guard<mutex> lock(m); cnt++; }
            randomStr(5);  // Имитация работы между блокировками
        }
    }
};
```

**Как работает:**
- `lock_guard` - RAII паттерн, автоматически выпускает мьютекс при выходе из скопа
- Только один поток может находиться в критической секции одновременно
- Остальные потоки блокируются и ждут

**Преимущества:**
✅ Простота и надёжность
✅ Гарантирует взаимную блокировку
✅ Работает при наличии конфликтов

**Недостатки:**
❌ Медленнее, чем atomic операции (если конфликтов мало)
❌ Может привести к context switching

**Когда использовать:**
- Защита сложных структур данных (не одной переменной)
- Когда критическая секция относительно длинная

---

#### 2️⃣ SEMAPHORE (Подсчитываемый семафор)

```cpp
class SemaphoreTest {
    counting_semaphore<1> sem{1};  // <1> - максимум 1 разрешение
    int cnt = 0;
    
    void benchmark() {
        for (int j = 0; j < ITERATIONS; ++j) {
            sem.acquire();      // Захватить семафор
            cnt++;
            randomStr(5);
            sem.release();      // Освободить семафор
        }
    }
};
```

**Как работает:**
- `counting_semaphore<1>` - начальное значение 1
- `acquire()` - уменьшает счётчик, ждёт если счётчик = 0
- `release()` - увеличивает счётчик, пробуждает ожидающий поток
- При значении 1 работает как mutex

**Преимущества:**
✅ Можно установить `counting_semaphore<N>` для N одновременных доступов
✅ Гибче чем mutex для контроля пула ресурсов

**Недостатки:**
❌ Медленнее mutex на простых случаях
❌ Сложнее отладить deadlocks

**Когда использовать:**
- Контроль доступа к пулу ресурсов (например, N соединений БД)
- Синхронизация producer-consumer

---

#### 3️⃣ BARRIER (Барьер синхронизации)

```cpp
class BarrierTest {
    barrier<> bar{THREADS};  // Все 8 потоков должны встретиться
    
    void benchmark() {
        for (int iter = 0; iter < 100; ++iter) {
            // Каждый поток делает работу
            randomStr(5);
            
            // Все потоки ждут друг друга в этой точке
            bar.arrive_and_wait();
            
            cnt++;
        }
    }
};
```

**Как работает:**
- `barrier<>` - создаёт точку синхронизации для всех потоков
- `arrive_and_wait()` - поток ждёт, пока не придут все остальные
- Когда все пришли, все вместе продолжают

**Визуально:**

```
Thread 0:  [Work] -------- BARRIER (wait) -------- [Continue]
Thread 1:  [Work] - BARRIER (wait) -------------- [Continue]
Thread 2:  [Work] ---------- BARRIER (wait) ------ [Continue]
```

**Преимущества:**
✅ Гарантирует, что все потоки достигли точки
✅ Полезен для итеративных алгоритмов

**Недостатки:**
❌ Один медленный поток замораживает все остальные
❌ Может быть узким местом в перформансе

**Когда использовать:**
- Параллельные вычисления (Jacobi iteration, matrix multiplication)
- Фазовые алгоритмы (все потоки должны закончить фазу 1, прежде чем начать фазу 2)

---

#### 4️⃣ SPINLOCK (Атомарный спин-лок)

```cpp
class SpinLockTest {
    atomic<bool> flag{false};
    
    void benchmark() {
        for (int j = 0; j < ITERATIONS; ++j) {
            // Крутиться в цикле, пока flag не будет false
            while (flag.exchange(true, memory_order_acquire));
            
            cnt++;
            randomStr(5);
            
            flag.store(false, memory_order_release);
        }
    }
};
```

**Как работает:**
```
exchange(true, acquire):
  1. Атомарно: прочитать текущее значение flag
  2. Атомарно: установить flag = true
  3. Вернуть старое значение
  4. Если старое значение было true → крутиться в while
  5. Если старое значение было false → выход из while (мы захватили лок)
```

**Memory ordering:**
- `memory_order_acquire` - память ПОСЛЕ не может переместиться ПЕРЕД этой операцией
- `memory_order_release` - память ДО не может переместиться ПОСЛЕ этой операции

**Преимущества:**
✅ Очень быстро на многоядерных системах при малом конфликте
✅ Нет системного вызова (kernel call)

**Недостатки:**
❌ **100% CPU usage** - потоки крутятся в цикле, потребляют электроэнергию
❌ Худше чем mutex при высоком конфликте
❌ Может быть медленнее при наличии context switching

**Когда использовать:**
- ОЧЕНЬ короткие критические секции (несколько наносекунд)
- На системах с большим количеством ядер
- Когда конфликт редкий

---

#### 5️⃣ SPINWAIT (Атомарный счётчик без синхронизации)

```cpp
class SpinWaitTest {
    atomic<int> cnt{0};  // Просто атомарный счётчик
    
    void benchmark() {
        for (int j = 0; j < ITERATIONS; ++j) {
            cnt.fetch_add(1, memory_order_relaxed);  // Просто +1
            randomStr(5);
        }
    }
};
```

**Как работает:**
- `fetch_add` - атомарный инкремент
- `memory_order_relaxed` - нет синхронизации памяти, только гарантия атомарности

**Преимущества:**
✅ **Самый быстрый вариант!** (нет блокировок)
✅ Всегда прогрессирует
✅ Минимальный overhead

**Недостатки:**
❌ **ОПАСНО** - нет синхронизации, может быть data race
❌ `cnt` может иметь неправильное значение из-за отсутствия ordering
❌ Работает только если критическая секция очень простая

**Когда использовать:**
- Только для read-only операций или простых счётчиков
- Когда порядок операций неважен
- Для high-performance счётчиков (как Prometheus metrics)

---

#### 6️⃣ MONITOR (Mutex + Condition Variable)

```cpp
class MonitorTest {
    mutex m;
    condition_variable cv;  // Не используется в коде! 
    
    void benchmark() {
        for (int j = 0; j < ITERATIONS; ++j) {
            { unique_lock<mutex> lock(m); cnt++; }
            randomStr(5);
        }
    }
};
```

**⚠️ ПРОБЛЕМА В КОДЕ:**
Здесь `condition_variable` объявлена, но **не используется**! 

Это просто mutex, но более тяжёлый (т.к. использует `unique_lock` вместо `lock_guard`).

**Как должна быть реальная Monitor (пример producer-consumer):**

```cpp
class ProperMonitor {
    mutex m;
    condition_variable cv;
    queue<int> buffer;
    const int MAX_SIZE = 10;
    
    void produce(int value) {
        unique_lock<mutex> lock(m);
        
        // Ждём, пока буфер не будет готов
        cv.wait(lock, [this]() { return buffer.size() < MAX_SIZE; });
        
        buffer.push(value);
        lock.unlock();
        cv.notify_one();  // Пробудить consumer
    }
    
    int consume() {
        unique_lock<mutex> lock(m);
        
        // Ждём, пока буфер не будет готов
        cv.wait(lock, [this]() { return !buffer.empty(); });
        
        int value = buffer.front();
        buffer.pop();
        lock.unlock();
        cv.notify_one();  // Пробудить producer
        
        return value;
    }
};
```

**Преимущества:**
✅ Позволяет потокам ждать события без busy-wait
✅ Эффективнее чем polling

**Недостатки:**
❌ Более тяжелая чем простой mutex
❌ Сложнее отладить (spurious wakeups)

---

### 📊 Сравнение примитивов

| Примитив | Скорость | Потребление CPU | Применение |
|----------|----------|-----------------|-----------|
| SpinWait | ⚡⚡⚡ | 💥💥💥 | Счётчики без синхронизации |
| SpinLock | ⚡⚡ | 💥💥 | Короткие критические секции |
| Atomic | ⚡⚡ | ✓ | Однопоточные операции |
| Semaphore | ⚡ | ✓ | Пулы ресурсов |
| Mutex | ⚡ | ✓ | Сложные структуры |
| Monitor | 💤 | ✓ | Синхронизация событий |
| Barrier | 💤 | ✓ | Фазовые алгоритмы |

---

### 🎯 Как запустить Task 1

```bash
cd /Users/ray/Proga/LB4/task1/build

# Пересоздать build если нужно
cmake ..
make

# Запустить
./sync_test
```

**Ожидаемый вывод:**
```
Threads: 8 | Iterations: 10000

=== MUTEX ===
Thread 0 (2100 ms)
Thread 1 (2150 ms)
Thread 2 (2090 ms)
...

=== SEMAPHORE ===
Thread 0 (2050 ms)
...

=== SPINWAIT ===
Thread 0 (500 ms)    <-- Значительно быстрее!
...
```

---

## TASK 2: Многопоточная обработка данных

### 📌 Общее описание

**Файл:** `task2/main.cpp`

**Цель:** Демонстрация ускорения обработки больших объёмов данных через параллелизм.

**Сценарий:** Необходимо обработать 100,000 сотрудников и вычислить средний возраст для каждой должности (junior, middle, senior).

**Параметры:**
- Количество сотрудников: **100,000**
- Количество потоков: **8**
- Должности: **3** типа (junior, middle, senior)

### 🔍 Подробный анализ

#### Этап 1: Генерация данных

```cpp
vector<Employee> generateEmployees(int count) {
    vector<Employee> employees;
    employees.reserve(count);  // Зарезервировать память
    
    static mt19937 gen(random_device{}());
    
    vector<string> first_names = {"Ivan", "Petr", ...};
    vector<string> last_names = {"Petrov", "Ivanov", ...};
    vector<string> grades = {"junior", "middle", "senior"};
    
    for (int i = 0; i < count; ++i) {
        Employee emp;
        emp.name = first_names[...] + " " + last_names[...];
        emp.gender = gender_dis(gen) == 0 ? 'M' : 'F';
        emp.birth_year = year_dis(gen);  // 1970-2005
        emp.grade = grades[...];
        employees.push_back(emp);
    }
    
    return employees;
}
```

**Структура Employee:**
```cpp
struct Employee {
    string name;           // "Ivan Petrov"
    char gender;           // 'M' или 'F'
    int birth_year;        // 1970-2005
    string grade;          // "junior", "middle", "senior"
};
```

---

#### Этап 2: Однопоточная обработка

```cpp
map<string, double> processSingleThread(const vector<Employee>& employees) {
    map<string, pair<int, int>> grade_stats;  
    // grade_stats["junior"] = {sum_ages, count}
    
    for (const auto& emp : employees) {
        int age = getAge(emp.birth_year);  // 2024 - birth_year
        grade_stats[emp.grade].first += age;      // Сумма возрастов
        grade_stats[emp.grade].second += 1;       // Количество
    }
    
    // Вычислить средние значения
    map<string, double> results;
    for (const auto& [grade, stats] : grade_stats) {
        results[grade] = (double)stats.first / stats.second;
    }
    
    return results;
}
```

**Сложность:** O(N) = O(100,000)

**Визуально:**
```
junior: [1,2,3,4,5,6,7,8,9,10] → sum=55, count=10 → avg=5.5
middle: [2,3,4,5,6,7,8,9,10,11] → sum=65, count=10 → avg=6.5
senior: [3,4,5,6,7,8,9,10,11,12] → sum=75, count=10 → avg=7.5
```

---

#### Этап 3: Многопоточная обработка

**Архитектура:**

```
            100,000 employees
                   |
        ___________|___________
       |     |     |     |     |     |     |     |
    Chunk Chunk Chunk Chunk Chunk Chunk Chunk Chunk
     0-12k 12-25k 25-37k ...              75-87k 87-100k
       |     |     |     |     |     |     |     |
    [T0]  [T1]  [T2]  [T3]  [T4]  [T5]  [T6]  [T7]
       |     |     |     |     |     |     |     |
    local  local local local local local local local
    stats  stats stats stats stats stats stats stats
       |     |     |     |     |     |     |     |
       └─────┴─────┴─────┴─────┴─────┴─────┴─────┘
                    MUTEX lock
                       |
                  Merge results
```

**Код многопоточной обработки:**

```cpp
class MultiThreadProcessor {
    const vector<Employee>& employees;
    map<string, pair<long long, long long>> grade_stats;  // Глобальная статистика
    mutex stats_mutex;  // Защита при merge
    
public:
    void processChunk(int start, int end) {
        // 1. Локальная обработка БЕЗ мьютекса (быстро!)
        map<string, pair<long long, long long>> local_stats;
        
        for (int i = start; i < end; ++i) {
            const auto& emp = employees[i];
            int age = getAge(emp.birth_year);
            local_stats[emp.grade].first += age;
            local_stats[emp.grade].second += 1;
        }
        
        // 2. Merge БЕЗ конфликтов (под мьютексом)
        {
            lock_guard<mutex> lock(stats_mutex);
            for (const auto& [grade, stats] : local_stats) {
                grade_stats[grade].first += stats.first;
                grade_stats[grade].second += stats.second;
            }
        }
    }
};
```

**Главная функция многопоточной обработки:**

```cpp
map<string, double> processMultiThread(const vector<Employee>& employees, int num_threads) {
    MultiThreadProcessor processor(employees);
    vector<thread> threads;
    
    // Разделить на chunks
    int chunk_size = employees.size() / num_threads;  // 100,000 / 8 = 12,500
    
    for (int i = 0; i < num_threads; ++i) {
        int start = i * chunk_size;
        int end = (i == num_threads - 1) ? employees.size() : (i + 1) * chunk_size;
        
        // Создать поток, который обработает chunk
        threads.emplace_back(&MultiThreadProcessor::processChunk, &processor, start, end);
    }
    
    // Ждём завершения всех потоков
    for (auto& t : threads) {
        t.join();
    }
    
    return processor.getResults();
}
```

---

#### Этап 4: Бенчмарк и сравнение

```cpp
int main() {
    // Генерирование данных
    auto employees = generateEmployees(EMPLOYEES_COUNT);
    
    // Однопоточная обработка
    auto start_single = chrono::high_resolution_clock::now();
    auto results_single = processSingleThread(employees);
    auto end_single = chrono::high_resolution_clock::now();
    auto time_single = chrono::duration_cast<chrono::milliseconds>(end_single - start_single);
    
    // Многопоточная обработка
    auto start_multi = chrono::high_resolution_clock::now();
    auto results_multi = processMultiThread(employees, THREADS);
    auto end_multi = chrono::high_resolution_clock::now();
    auto time_multi = chrono::duration_cast<chrono::milliseconds>(end_multi - start_multi);
    
    // Вывод результатов
    cout << "Single thread time:  " << time_single.count() << " ms\n";
    cout << "Multi thread time:   " << time_multi.count() << " ms\n";
    
    // Метрики производительности
    double speedup = (double)time_single.count() / time_multi.count();
    double efficiency = speedup / THREADS * 100;
    
    cout << "Speedup:             " << speedup << "x\n";
    cout << "Efficiency:          " << efficiency << "%\n";
}
```

---

### 📊 Ожидаемые результаты

**Типичный вывод:**

```
Generating 100000 employees...
Done!

SINGLE THREAD PROCESSING 
Time: 150 ms
Results:
  junior: 35.2 years
  middle: 40.1 years
  senior: 45.3 years

MULTI THREAD PROCESSING (8 threads) 
Time: 45 ms
Results:
  junior: 35.2 years
  middle: 40.1 years
  senior: 45.3 years

COMPARISON
Single thread time:  150 ms
Multi thread time:   45 ms
Speedup:             3.3x
Efficiency:          41%
```

---

### 🎯 Анализ Speedup и Efficiency

**Speedup = Time_single / Time_multi**
- Идеально для N потоков: N (но редко достигается)
- Реально: 2-4x для 8 потоков

**Efficiency = Speedup / THREADS × 100%**
- Идеально: 100% (каждый поток даёт ровно 1x ускорение)
- Реально: 40-50% (есть overhead на создание потоков и merge)

**Почему efficiency < 100%?**
1. Overhead на создание потоков
2. Merge под мьютексом (8 потоков ждут друг друга)
3. Cache misses
4. Неравномерное распределение работы

---

### 💡 Оптимизации

**Текущий подход:**
- Каждый поток накапливает в своем `local_stats`
- Один раз merge под мьютексом

**Если бы было плохо:**
```cpp
// ❌ ПЛОХО: Много мьютекса
for (int i = start; i < end; ++i) {
    lock_guard<mutex> lock(stats_mutex);  // СЛИШКОМ ЧАСТО!
    grade_stats[employees[i].grade].first += ...;
}

// ✅ ХОРОШО: Один merge
local_stats = process chunk
lock_guard<mutex> lock(stats_mutex);
merge(global, local);
```

---

### 🎯 Как запустить Task 2

```bash
cd /Users/ray/Proga/LB4/task2/build
cmake ..
make
./employee_test
```

---

## TASK 3: Алгоритм банкира

### 📌 Общее описание

**Файл:** `task3/main.cpp`

**Цель:** Реализация **Banker's Algorithm** - классического алгоритма для избежания deadlock'ов при распределении ресурсов.

**Проблема, которую решает:**
```
Есть 3 ресурса: A, B, C
Есть 5 процессов: P0-P4

Процесс P0 захватил: A=1, B=0, C=0
Процесс P1 захватил: A=1, B=1, C=0
Процесс P2 захватил: A=2, B=0, C=1
Процесс P3 захватил: A=0, B=1, C=1
Процесс P4 захватил: A=0, B=0, C=1

ДОСТУПНО: A=6, B=3, C=5

Может ли процесс P0 запросить A=1, B=2, C=0?
Ответ зависит от системы - есть ли риск deadlock'а!
```

---

### 🔍 Подробный анализ

#### Структура данных

```cpp
class BankersAlgorithm {
private:
    int num_processes;      // Количество процессов (5)
    int num_resources;      // Количество типов ресурсов (3)
    
    vector<vector<int>> max_need;   // max_need[i][j] = максимум ресурса j, который может потребоваться процессу i
    vector<vector<int>> allocated;  // allocated[i][j] = сколько ресурса j выделено процессу i
    vector<int> available;          // available[j] = сколько ресурса j свободно
    
    mutex banker_mutex;  // Синхронизация
};
```

**Пример инициализации:**

```
Процессы: 5, Ресурсы: 3 (A, B, C)

max_need:
  P0: [7, 5, 3]   (макс нужно: 7-A, 5-B, 3-C)
  P1: [3, 2, 2]
  P2: [9, 0, 2]
  P3: [2, 2, 2]
  P4: [4, 3, 3]

allocated: (начально все 0)
  P0: [0, 0, 0]
  P1: [0, 0, 0]
  P2: [0, 0, 0]
  P3: [0, 0, 0]
  P4: [0, 0, 0]

available: [10, 5, 7]  (всего ресурсов)
```

---

#### Алгоритм запроса ресурсов

```cpp
bool requestResources(int process_id, const vector<int>& request) {
    // 1. ПРОВЕРКА: не превышает ли запрос максимум?
    for (int i = 0; i < num_resources; ++i) {
        if (request[i] > max_need[process_id][i] - allocated[process_id][i]) {
            return false;  // ❌ Процесс запрашивает больше, чем ему может быть дано
        }
        if (request[i] > available[i]) {
            return false;  // ❌ Нет достаточно свободных ресурсов
        }
    }
    
    // 2. ПРОБНОЕ ВЫДЕЛЕНИЕ: выделить ресурсы условно
    for (int i = 0; i < num_resources; ++i) {
        available[i] -= request[i];
        allocated[process_id][i] += request[i];
    }
    
    // 3. ПРОВЕРКА БЕЗОПАСНОСТИ: может ли система избежать deadlock'а?
    if (isSafe()) {
        return true;  // ✅ Выделение подтверждено!
    } else {
        // 4. ОТКАТ: вернуть ресурсы обратно
        for (int i = 0; i < num_resources; ++i) {
            available[i] += request[i];
            allocated[process_id][i] -= request[i];
        }
        return false;  // ❌ Запрос отклонён (риск deadlock'а)
    }
}
```

---

#### Ключевая функция: `isSafe()`

**Назначение:** Проверить, существует ли безопасная последовательность завершения всех процессов.

**Алгоритм:**

```cpp
bool isSafe() {
    // 1. Инициализация
    vector<int> work = available;           // Работаем с копией available
    vector<bool> finish(num_processes, false);
    int count = 0;  // Сколько процессов завершилось
    
    // 2. Основной цикл: пока не завершились все процессы
    while (count < num_processes) {
        bool found = false;  // Нашли процесс, который может завершиться?
        
        // 3. Поиск процесса, который может завершиться
        for (int i = 0; i < num_processes; ++i) {
            if (finish[i]) continue;  // Уже завершился, пропускаем
            
            // 4. Проверка: может ли процесс i завершиться?
            bool can_finish = true;
            for (int j = 0; j < num_resources; ++j) {
                int need = max_need[i][j] - allocated[i][j];  // Сколько ещё нужно
                if (work[j] < need) {
                    can_finish = false;  // Не хватает ресурса j
                    break;
                }
            }
            
            // 5. Если может завершиться
            if (can_finish) {
                // Процесс завершается и освобождает все свои ресурсы
                for (int j = 0; j < num_resources; ++j) {
                    work[j] += allocated[i][j];
                }
                finish[i] = true;
                found = true;
                count++;
                break;  // Начнём сначала с нового набора available
            }
        }
        
        // 6. Если не нашли ни одного процесса, который может завершиться
        if (!found) {
            return false;  // ❌ DEADLOCK - не все процессы смогут завершиться
        }
    }
    
    return true;  // ✅ SAFE - все процессы могут завершиться
}
```

---

### 📋 Пример работы

**Инициализация:**
```
Process 0: need [7,5,3], allocated [0,0,0]
Process 1: need [3,2,2], allocated [0,0,0]
Process 2: need [9,0,2], allocated [0,0,0]
Process 3: need [2,2,2], allocated [0,0,0]
Process 4: need [4,3,3], allocated [0,0,0]

Available: [10, 5, 7]
```

**Процесс P0 запрашивает [0, 1, 0]:**

```
Шаг 1: Проверка базовых условий
  request[0]=0 <= max_need[0][0]-allocated[0][0] = 7-0 = 7 ✓
  request[0]=0 <= available[0] = 10 ✓
  [аналогично для других]

Шаг 2: Пробное выделение
  allocated[0] = [0,1,0]
  available = [10,4,7]

Шаг 3: Проверка безопасности (isSafe)
  work = [10,4,7]
  
  Итерация 1:
    P0: need=[7,4,3], work=[10,4,7] - может завершиться (7≤10, 4≤4, 3≤7)
    Завершается, освобождает [0,1,0]
    work = [10,5,7]
  
  Итерация 2:
    P1: need=[3,2,2], work=[10,5,7] - может завершиться
    work = [13,7,9]
  
  ...все остальные смогут завершиться
  
  Результат: SAFE = true

Ответ: ✅ GRANTED
```

---

### 🎯 Когда Banker's Algorithm отклоняет запрос

**Пример deadlock сценария:**

```
Предположим:
  available = [1, 0, 0]  (осталось только 1-A)
  
  P0: allocated [2,1,0], need [7,4,3]
  P1: allocated [0,1,1], need [3,1,1]
  P2: allocated [0,0,1], need [9,0,1]

P0 запрашивает [0, 0, 1] (нужна одна C)

После выделения:
  P0: allocated [2,1,1], need [5,3,2]
  available = [1, 0, 0]

isSafe проверка:
  work = [1, 0, 0]
  
  P0: need [5,3,2] - НЕ МОЖЕТ (нужна B=3, есть 0)
  P1: need [3,1,1] - НЕ МОЖЕТ (нужна A=3, есть 1)
  P2: need [9,0,1] - НЕ МОЖЕТ (нужна A=9, есть 1)
  
  Ни один процесс не может завершиться!
  
Результат: ❌ DENIED (deadlock risk)
```

---

### 🏃 Главная функция (многопоточное тестирование)

```cpp
int main() {
    BankersAlgorithm banker(5, 3);  // 5 процессов, 3 ресурса
    
    vector<int> total_resources = {10, 5, 7};
    vector<vector<int>> max_needs = {
        {7, 5, 3},   // P0
        {3, 2, 2},   // P1
        {9, 0, 2},   // P2
        {2, 2, 2},   // P3
        {4, 3, 3}    // P4
    };
    
    banker.initialize(total_resources, max_needs);
    
    // Создание потоков - каждый процесс симулирует работу
    vector<thread> threads;
    
    for (int pid = 0; pid < 5; ++pid) {
        threads.emplace_back([&banker, pid]() {
            for (int req = 0; req < 3; ++req) {
                vector<int> request = {dis(gen), dis(gen), dis(gen)};
                
                if (banker.requestResources(pid, request)) {
                    cout << "Process " << pid << " requests [" << request << "] -> GRANTED\n";
                    this_thread::sleep_for(chrono::milliseconds(50));
                    banker.releaseResources(pid, request);
                } else {
                    cout << "Process " << pid << " requests [" << request << "] -> DENIED\n";
                }
            }
        });
    }
    
    for (auto& t : threads) t.join();
}
```

---

### 📊 Ожидаемый вывод

```
=== BANKER'S ALGORITHM ===
Deadlock avoidance algorithm

Initial state:
Available resources: 10 5 7 
Allocated:
  Process 0: 0 0 0 
  Process 1: 0 0 0 
  ...

Process 0 requests: 1 2 1 -> GRANTED
Process 1 requests: 0 1 2 -> GRANTED
Process 2 requests: 3 0 1 -> GRANTED
Process 3 requests: 1 1 0 -> GRANTED
Process 4 requests: 2 2 1 -> DENIED (deadlock risk)
...

Final state:
Available resources: 8 1 2
Allocated:
  Process 0: 1 2 1
  ...
```

---

### 🎯 Как запустить Task 3

```bash
cd /Users/ray/Proga/LB4/task3/build
cmake ..
make
./bankers_test
```

---

## Как запускать

### 🚀 Способ 1: Запустить одну задачу

```bash
# Task 1
cd /Users/ray/Proga/LB4/task1/build
cmake ..
make
./sync_test

# Task 2
cd /Users/ray/Proga/LB4/task2/build
cmake ..
make
./employee_test

# Task 3
cd /Users/ray/Proga/LB4/task3/build
cmake ..
make
./bankers_test
```

### 🚀 Способ 2: Запустить все сразу

```bash
#!/bin/bash

for task in task1 task2 task3; do
    echo "========================================="
    echo "Building and running $task..."
    echo "========================================="
    
    cd /Users/ray/Proga/LB4/$task/build
    cmake .. 2>/dev/null
    make clean 2>/dev/null
    make
    
    # Найти и запустить исполняемый файл
    exe=$(ls -1 | grep -E '^[a-z_]+_test$')
    if [ -n "$exe" ]; then
        ./$exe
    fi
    
    echo ""
done
```

### 🚀 Способ 3: Полная пересборка с нуля

```bash
for task in task1 task2 task3; do
    echo "Building $task..."
    cd /Users/ray/Proga/LB4/$task
    rm -rf build
    mkdir build
    cd build
    cmake ..
    make
    exe=$(ls -1 | grep -E '^[a-z_]+_test$')
    echo "Running $exe..."
    ./$exe
    echo ""
done
```

---

## 📝 Итоговая таблица

| Task | Тема | Файл | Исполняемый файл |
|------|------|------|------------------|
| 1 | Примитивы синхронизации | `task1/main.cpp` | `sync_test` |
| 2 | Многопоточная обработка данных | `task2/main.cpp` | `employee_test` |
| 3 | Алгоритм банкира | `task3/main.cpp` | `bankers_test` |

---

**Конец Code Review**

*Дата: 23 декабря 2025*
