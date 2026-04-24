#include <iostream>
#include <fstream>
#include <string>
#include <vector>
#include <sstream>

struct range {
    long long min; // we use long long as we need to handle numbers up to 10^12, which is larger than the maximum value of int (2^31-1)
    long long max;
};

std::vector<std::string> split (const std::string &s, char delim) {
    std::vector<std::string> result;
    std::stringstream ss (s);
    std::string item;

    while (getline (ss, item, delim)) {
        result.push_back (item);
    }

    return result;
}

// Function to read ranges from a file and return a vector of range structs
std::vector<range> parseFile(std::string filePath) {

    // create a vector to hold the ranges
    std::vector<range> ranges; 
    std::ifstream file(filePath);

    // open file and read line by line
    if (file.is_open()) {
        std::string line;
        while (std::getline(file, line)) {
            
            // split the line by comma to get the individual ranges
            std::vector<std::string> ranges_unparsed = split(line, ',');

            // extract the range and append to the vector
            range r;
            for (const auto& part : ranges_unparsed) {
                std::vector<std::string> parts = split(part, '-');
                r.min = std::stoll(parts[0]);
                r.max = std::stoll(parts[1]);
                ranges.push_back(r);
            }
        }
        file.close();
    }
    return ranges;
}

// Function to find invalid IDs in a given range and append them to the provided vector
// provided vector is passed by reference to avoid copying and allow modification of the original vector
void findInvalidIDsInRange(std::vector<long long>* IDs, range r, bool debug=false) {
    for (long long i = r.min; i <= r.max; i++) {
        std::string num_str = std::to_string(i);
        int num_digits = num_str.size();

        // Only check even-digit numbers
        if (num_digits % 2 != 0) {
            continue; // skip numbers with an odd number of digits
        }

        for (int j = 0; j < num_digits / 2; j++) {
            if (num_str[j] != num_str[num_digits - 1 - j]) {
                continue; // skip numbers that are not palindromic
            }
        }

        if (num_str.substr(0, num_digits/2) == num_str.substr(num_digits / 2, num_digits-1)) {

            if (debug) {
                printf("Found invalid ID: %lld\n", i);
            }
            // IDs->push_back(i); // -> push_back to the vector pointed to by IDs
            // The arrow operator -> is just syntactic sugar for dereferencing and accessing in one step.
            (*IDs).push_back(i);
        }
    }
}

void findInvalidIDsInRange2(std::vector<long long>* IDs, range r, bool debug=false) {
    for (long long i = r.min; i <= r.max; i++) {
        std::string num_str = std::to_string(i);
        int num_digits = num_str.size();


        // need to check of the size of the repeatable section

        /// first checking if its a single char
        // then checking if its a 2 char repeatable section
        // then 3
        // up to half the number of digits, because the repeatable section can't be larger than half the number of digits, otherwise it would overlap with itself and not be a valid repeatable section

        bool invalidID = false;
        for (int chunk_size = 1; chunk_size <= num_digits / 2; chunk_size++) {

            // Only check chunk sizes that divide evenly (no remainder)
            if (num_digits % chunk_size != 0) {
                continue;
            }

            int num_of_chunks = num_digits / chunk_size;
            bool all_match = true;

            for (int chunk_num = 1; chunk_num < num_of_chunks; chunk_num++) {
                // do all the chunks match
                if (num_str.substr(0, chunk_size) != num_str.substr(chunk_size * chunk_num,  chunk_size)) {
                    all_match = false;
                    break;
                }
            }

            if (all_match) {
                invalidID = true;
                break; // if we found a valid repeatable section, we can stop checking for larger chunk sizes
            }
        }

        if (invalidID) {
            if (debug) {
                printf("Found invalid ID: %lld\n", i);
            }
            (*IDs).push_back(i);
            
        }
    }
}

// count number of times the dial touches 0 after processing all commands
long long Part1(std::string input, bool debug=false) {
    std::vector<range> ranges = parseFile(input);
    std::vector<long long> invalidIDs = {};

    for (const auto& range : ranges) {

        if (debug){
            printf("\nProcessing range: %lld-%lld\n", range.min, range.max);
        }

        // pass a refence to the vector of invalid IDs to the function so it can modify the original vector
        // so the function recieves a pointer to the vector, we dereference it using *IDs to access the original vector and modify it directly
        findInvalidIDsInRange(&invalidIDs, range, debug);
    }

    long long ans = 0;
    for (const auto& id : invalidIDs) {
        ans += id;
    }

    return ans;
}

// count number of times the dial returns to 0 after processing all commands
long long Part2(std::string input, bool debug=false) {
    std::vector<range> ranges = parseFile(input);
    std::vector<long long> invalidIDs = {};

    for (const auto& range : ranges) {

        if (debug){
            printf("\nProcessing range: %lld-%lld\n", range.min, range.max);
        }

        // pass a refence to the vector of invalid IDs to the function so it can modify the original vector
        // so the function recieves a pointer to the vector, we dereference it using *IDs to access the original vector and modify it directly
        findInvalidIDsInRange2(&invalidIDs, range, debug);
    }

    long long ans = 0;
    for (const auto& id : invalidIDs) {
        ans += id;
    }

    return ans;
}

int main() {
    printf("Day 02\n");
    printf("Tests  : Answer to Part 1 = %lld\n", Part1("tests.txt", false));
    printf("Inputs : Answer to Part 1 = %lld\n", Part1("inputs.txt", false));
    printf("Tests  : Answer to Part 2 = %lld\n", Part2("tests.txt", false));
    printf("Inputs : Answer to Part 2 = %lld\n", Part2("inputs.txt", false));
    return 0;
}
