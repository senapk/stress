#include <iostream>
#include <vector>
#include <sstream>
#include <iomanip> //setprecision
using namespace std;

inline int count(vector<int> vet, int x) {
    (void) vet;
    (void) x;
    // DEL!
    int count { 0 };
    for (auto elem : vet)
        if (elem == x) 
            count += 1;
    return count;
    // ACT!
    // return 0;
}

inline int sum(vector<int> vet) {
    (void) vet;
    // DEL!
    int total { 0 };
    for (auto elem : vet)
        total += abs(elem);
    return total;
    // ACT!
    // return 0;
}

inline double average(const vector<int>& vet) {
    // (void) vet;
    // DEL!
    double sum = 0.0;
    for (auto value : vet)
        sum += abs(value);
    return sum / vet.size();
    // ACT!
    // return 0;
}

inline string more_men(const vector<int>& vet) {
    (void) vet;
    // DEL!
    int men { 0 };
    int women { 0 };
    for (auto elem : vet) {
        if (elem > 0)
            men += 1;
        else
            women += 1;
    }
    return men == women ? "draw" : (men > women ? "men" : "women");
    // ACT!
    // return "";
}

inline string half_compare(const vector<int>& vet) {
    (void) vet;
    // DEL!
    int first { 0 };
    int second { 0 };
    int size = vet.size(); 
    int half = size / 2;
    for (int i = 0; i < size; i++) {
        auto value = abs(vet[i]);
        if (size % 2 == 1 &&  i == half)
            continue;
        else if (i < half)
            first += value;
        else
            second += value;
    }
    return first == second ? "draw" : (first > second ? "first" : "second");
    // ACT!
    // return "";
}

inline string sex_battle(const vector<int>& vet) {
    (void) vet;
    // DEL!
    int men_sum {0}, women_sum {0};
    int men {0}, women {0};
    for (auto elem : vet) {
        if (elem > 0) {
            men += 1;
            men_sum += abs(elem);
        } else {
            women += 1;
            women_sum += abs(elem);
        }
    }
    men_sum /= men;
    women_sum /= women;
    
    return men_sum == women_sum ? "draw" : (men_sum > women_sum ? "men" : "women");
    // ACT!
    // return "";
}

vector<int> str2vet(string s);
vector<string> split(string s, char delim);

int main() {
    while (true) {

        string line, cmd;
        getline(cin, line);
        cout << "$" << line << endl;

        auto args = split(line, ' ');

        if (args[0] == "end") {
            break;
        } else if (args[0] == "count") {
            cout << count(str2vet(args[1]), stoi(args[2])) << endl;
        } else if (args[0] == "sum") {
            cout << sum(str2vet(args[1])) << endl;
        } else if (args[0] == "more_men") {
            cout << more_men(str2vet(args[1])) << endl;
        } else if (args[0] == "half_compare") {
            cout << half_compare(str2vet(args[1])) << endl;
        } else if (args[0] == "more_men_or_women") {
            cout << more_men(str2vet(args[1])) << endl;
        } else if (args[0] == "sex_battle") {
            cout << sex_battle(str2vet(args[1])) << endl;
        } else if (args[0] == "average") {
            cout << fixed << setprecision(2) << average(str2vet(args[1])) << endl;
        } else {
            cout << "fail: unknown command" << endl;
        }
    }     
}

vector<int> str2vet(string s) {
    vector<int> vet;
    auto sub = s.substr(1, s.size() - 2);
    stringstream ss(sub);
    string token;
    while (getline(ss, token, ',')) {
        vet.push_back(stoi(token));
    }
    return vet;
}

vector<string> split(string s, char delim) {
    vector<string> tokens;
    stringstream ss(s);
    string token;
    while (getline(ss, token, delim)) {
        tokens.push_back(token);
    }
    return tokens;
}