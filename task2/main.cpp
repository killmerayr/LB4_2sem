#include <iostream>
#include <vector>
#include <string>
#include <chrono>
#include <thread>
#include <mutex>
#include <random>
#include <map>
#include <ctime>

using namespace std;

// Структура сотрудника
struct Employee {
    string name;
    char gender;        // M или F
    int birth_year;
    string grade;       // junior, middle, senior
};

constexpr int EMPLOYEES_COUNT = 1000000;
constexpr int THREADS = 1000;

// Сгенерировать случайные данные
vector<Employee> generateEmployees(int count) {
    vector<Employee> employees;
    employees.reserve(count);
    
    static mt19937 gen(random_device{}());
    uniform_int_distribution<> year_dis(1970, 2005);
    uniform_int_distribution<> gender_dis(0, 1);
    uniform_int_distribution<> grade_dis(0, 2);
    uniform_int_distribution<> name_dis(0, 9);
    
    vector<string> first_names = {"Ivan", "Petr", "Alexey", "Dmitry", "Sergey", 
                                   "Anna", "Elena", "Maria", "Olga", "Irina"};
    vector<string> last_names = {"Petrov", "Ivanov", "Sidorov", "Sokolov", "Lebedev",
                                  "Orlov", "Volkov", "Pavlov", "Smirnov", "Vasiliev"};
    vector<string> grades = {"junior", "middle", "senior"};
    
    for (int i = 0; i < count; ++i) {
        Employee emp;
        emp.name = first_names[name_dis(gen)] + " " + last_names[name_dis(gen)];
        emp.gender = gender_dis(gen) == 0 ? 'M' : 'F';
        emp.birth_year = year_dis(gen);
        emp.grade = grades[grade_dis(gen)];
        employees.push_back(emp);
    }
    
    return employees;
}

// Вычислить возраст
int getAge(int birth_year) {
    return 2025 - birth_year;
}

// ОДНОПОТОЧНАЯ ОБРАБОТКА 
map<string, double> processSingleThread(const vector<Employee>& employees) {
    map<string, pair<int, int>> grade_stats;  // grade -> (sum_age, count)
    
    for (const auto& emp : employees) {
        int age = getAge(emp.birth_year);
        grade_stats[emp.grade].first += age;
        grade_stats[emp.grade].second += 1;
    }
    
    map<string, double> results;
    for (const auto& [grade, stats] : grade_stats) {
        results[grade] = (double)stats.first / stats.second;
    }
    
    return results;
}

// МНОГОПОТОЧНАЯ ОБРАБОТКА 
class MultiThreadProcessor {
    const vector<Employee>& employees;
    map<string, pair<long long, long long>> grade_stats;  // grade -> (sum_age, count)
    mutex stats_mutex;
    
public:
    MultiThreadProcessor(const vector<Employee>& emps) : employees(emps) {}
    
    void processChunk(int start, int end) {
        map<string, pair<long long, long long>> local_stats;
        
        for (int i = start; i < end; ++i) {
            const auto& emp = employees[i];
            int age = getAge(emp.birth_year);
            local_stats[emp.grade].first += age;
            local_stats[emp.grade].second += 1;
        }
        
        // Merge с глобальной статистикой
        {
            lock_guard<mutex> lock(stats_mutex);
            for (const auto& [grade, stats] : local_stats) {
                grade_stats[grade].first += stats.first;
                grade_stats[grade].second += stats.second;
            }
        }
    }
    
    map<string, double> getResults() {
        map<string, double> results;
        for (const auto& [grade, stats] : grade_stats) {
            results[grade] = (double)stats.first / stats.second;
        }
        return results;
    }
};

map<string, double> processMultiThread(const vector<Employee>& employees, int num_threads) {
    MultiThreadProcessor processor(employees);
    vector<thread> threads;
    
    int chunk_size = employees.size() / num_threads;
    
    for (int i = 0; i < num_threads; ++i) {
        int start = i * chunk_size;
        int end = (i == num_threads - 1) ? employees.size() : (i + 1) * chunk_size;
        
        threads.emplace_back(&MultiThreadProcessor::processChunk, &processor, start, end);
    }
    
    for (auto& t : threads) {
        t.join();
    }
    
    return processor.getResults();
}

int main() {
    auto employees = generateEmployees(EMPLOYEES_COUNT);
    
    //  ОДНОПОТОЧНАЯ ОБРАБОТКА 
    cout << "SINGLE THREAD PROCESSING \n";
    auto start_single = chrono::high_resolution_clock::now();
    auto results_single = processSingleThread(employees);
    auto end_single = chrono::high_resolution_clock::now();
    auto time_single = chrono::duration_cast<chrono::milliseconds>(end_single - start_single);
    
    cout << "Time: " << time_single.count() << " ms\n";
    cout << "Results:\n";
    for (const auto& [grade, avg_age] : results_single) {
        cout << "  " << grade << ": " << avg_age << " years\n";
    }
    cout << "\n";
    
    // МНОГОПОТОЧНАЯ ОБРАБОТКА 
    cout << " MULTI THREAD PROCESSING (" << THREADS << " threads) \n";
    auto start_multi = chrono::high_resolution_clock::now();
    auto results_multi = processMultiThread(employees, THREADS);
    auto end_multi = chrono::high_resolution_clock::now();
    auto time_multi = chrono::duration_cast<chrono::milliseconds>(end_multi - start_multi);
    
    cout << "Time: " << time_multi.count() << " ms\n";
    cout << "Results:\n";
    for (const auto& [grade, avg_age] : results_multi) {
        cout << "  " << grade << ": " << avg_age << " years\n";
    }
    cout << "\n";
    
    //  СРАВНЕНИЕ 
    cout << "COMPARISON\n";
    double speedup = (double)time_single.count() / time_multi.count();
    double efficiency = speedup / THREADS * 100;
    
    cout << "Single thread time:  " << time_single.count() << " ms\n";
    cout << "Multi thread time:   " << time_multi.count() << " ms\n";
    cout << "Speedup:             " << speedup << "x\n";
    cout << "Efficiency:          " << efficiency << "%\n";
    
    return 0;
}
