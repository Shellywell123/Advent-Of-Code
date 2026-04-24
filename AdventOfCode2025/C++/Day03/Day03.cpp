#include <iostream>
#include <fstream>
#include <string>
#include <vector>
#include <sstream>
#include <cctype>

// Function to read ranges from a file and return a vector of range structs
std::vector<std::string> parseFile(std::string filePath) {

    // create a vector to hold the ranges
    std::vector<std::string> banks; 
    std::ifstream file(filePath);

    // open file and read line by line
    if (file.is_open()) {
        std::string line;
        while (std::getline(file, line)) {
            banks.push_back(line);
        }
        file.close();
    }
    return banks;
}

long long largestNJoltage(std::string bank, int N, bool debug=false) {

    std::string digits = ""; 
    int digit_index = 0;

    for (int n = N-1; n >=0; n--) {
        int digit = 0;
        
        for (size_t i = digit_index; i < bank.size() -n; i++) {
            if (!std::isdigit(static_cast<unsigned char>(bank[i]))) {
                continue;
            }
            int current_digit = bank[i] - '0';
            if (current_digit > digit) {
                digit = current_digit;
                digit_index = i + 1;  // Move past the digit we just used
            }
        }
        digits += std::to_string(digit);
    }

    long long max_joltage = std::stoll(digits);

    if (debug) {
        printf("%s -> %lld\n", bank.c_str(), max_joltage);
    }
    
    return max_joltage;
}


int Part1(std::string input, bool debug=false) {
    std::vector<std::string> banks = parseFile(input);
    std::vector<long long> invalidIDs = {};

    int ans = 0;
    for (const auto& bank : banks) {
        ans += largestNJoltage(bank, 2, debug);
    }

    return ans;
}

long long Part2(std::string input, bool debug=false) {
    std::vector<std::string> banks = parseFile(input);
    std::vector<long long> invalidIDs = {};

    long long ans = 0;
    for (const auto& bank : banks) {
        ans += largestNJoltage(bank, 12, debug);
    }

    return ans;
}

int main() {
    printf("Day 03\n");
    printf("Tests  : Answer to Part 1 = %d\n", Part1("tests.txt", false));
    printf("Inputs : Answer to Part 1 = %d\n", Part1("inputs.txt", false));
    printf("Tests  : Answer to Part 2 = %lld\n", Part2("tests.txt", false));
    printf("Inputs : Answer to Part 2 = %lld\n", Part2("inputs.txt", false));
    return 0;
}