#include <iostream>
#include <fstream>
#include <string>
#include <vector>
#include <sstream>
#include <cctype>

struct range {
    long long min;
    long long max;
};

struct cafeteria {
    std::vector<range> ranges;
    std::vector<long long> ingredients;
};


cafeteria parseFile(std::string filePath) {

    std::ifstream file(filePath);

    std::vector<range> ranges = {};
    std::vector<long long> ingredients = {};

    // open file and read line by line
    bool isIngredient = false;
    if (file.is_open()) {

        std::string line;
        while (std::getline(file, line)) {
                
            if (line == "") {
                isIngredient = true;
                continue;
            }

            if (isIngredient) {
                ingredients.push_back(std::stoll(line));
                continue;
            }

            range range = {
                .min = std::stoll(line.substr(0,line.find("-"))),
                .max = std::stoll(line.substr(line.find("-") + 1))
            };

            ranges.push_back(range);
        }
        file.close();
    }
    cafeteria cafeteria= {
        .ranges = ranges,
        .ingredients = ingredients
    };

    return cafeteria;
}

bool isIngredientIDinRanges(long long ingredientID, const std::vector<range>& ranges) {
    for (const auto& range : ranges) {
        if (ingredientID >= range.min && ingredientID <= range.max) {
            return true;
        }
    }
    return false;
}

std::vector<range> CleanRanges(const std::vector<range>& ranges) {
    std::vector<range> cleanedRanges;

    for (const auto& range : ranges) {
        bool isOverlapping = false;
        for (const auto& cleanedRange : cleanedRanges) {
            if ((range.min >= cleanedRange.min && range.min <= cleanedRange.max) ||
                (range.max >= cleanedRange.min && range.max <= cleanedRange.max) ||
                (cleanedRange.min >= range.min && cleanedRange.min <= range.max) ||
                (cleanedRange.max >= range.min && cleanedRange.max <= range.max)) {
                isOverlapping = true;
                break;
            }
        }
        if (!isOverlapping) {
            cleanedRanges.push_back(range);
        } else {
            // If the range overlaps with an existing cleaned range, we need to merge them
            for (auto& cleanedRange : cleanedRanges) {
                if ((range.min >= cleanedRange.min && range.min <= cleanedRange.max) ||
                    (range.max >= cleanedRange.min && range.max <= cleanedRange.max) ||
                    (cleanedRange.min >= range.min && cleanedRange.min <= range.max) ||
                    (cleanedRange.max >= range.min && cleanedRange.max <= range.max)) {
                    cleanedRange.min = std::min(cleanedRange.min, range.min);
                    cleanedRange.max = std::max(cleanedRange.max, range.max);
                }
            }
        }
    }

    return cleanedRanges;
}

int Part1(std::string input, bool debug=false) {
    cafeteria cafe = parseFile(input);

    if (debug) {
        for (const auto& range : cafe.ranges) {
                std::cout << range.min << " - " << range.max << std::endl;
            }

        for (const auto& ingredient : cafe.ingredients) {
            std::cout << ingredient << std::endl;
        }  
    }

    int ans = 0;

    for (const auto& ingredient : cafe.ingredients) {
        if (isIngredientIDinRanges(ingredient, cafe.ranges)) {
            ans++;
        }
    }

    return ans;
}

long long Part2(std::string input, bool debug=false) {
    cafeteria cafe = parseFile(input);

    // keep looping until we have no more overlapping ranges
    while (true) {
        std::vector<range> newRanges = CleanRanges(cafe.ranges);
        if (newRanges.size() == cafe.ranges.size()) {
            break;
        }
        cafe.ranges = newRanges;
    }

    if (debug) {
        for (const auto& range : cafe.ranges) {
                std::cout << range.min << " - " << range.max << std::endl;
            }
    }
    
    long long ans = 0;
    for (const auto& range : cafe.ranges) {
        ans += (range.max - range.min + 1);
    }

    return ans;
}

int main() {
    printf("Day 05\n");
    printf("Tests  : Answer to Part 1 = %d\n", Part1("tests.txt", false));
    printf("Inputs : Answer to Part 1 = %d\n", Part1("inputs.txt", false));
    printf("Tests  : Answer to Part 2 = %lld\n", Part2("tests.txt", false));
    printf("Inputs : Answer to Part 2 = %lld\n", Part2("inputs.txt", false));
    return 0;
}