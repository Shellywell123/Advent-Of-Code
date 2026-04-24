#include <iostream>
#include <fstream>
#include <string>
#include <vector>
#include <sstream>
#include <cctype>

std::vector<std::vector<char>> parseFile(std::string filePath) {

    // create a vector to hold the ranges
    std::vector<std::vector<char>> grid; 
    std::ifstream file(filePath);

    // open file and read line by line
    if (file.is_open()) {
        std::string line;
        while (std::getline(file, line)) {
            grid.push_back(std::vector<char>(line.begin(), line.end()));
        }
        file.close();
    }
    return grid;
}

bool canRollOfPaperBeAccessed(std::vector<std::vector<char>>& grid, int i, int j) {

    int directionsBlocked = 0;
    // check up
    if (i > 0 && grid[i-1][j] == '@') {
        directionsBlocked++;
    }
    // check down
    if (i < grid.size() - 1 && grid[i+1][j] == '@') {
        directionsBlocked++;
    }
    // check left
    if (j > 0 && grid[i][j-1] == '@') {
        directionsBlocked++;
    }
    // check right
    if (j < grid[i].size() - 1 && grid[i][j+1] == '@') {
        directionsBlocked++;
    }
    // top left
    if (i > 0 && j > 0 && grid[i-1][j-1] == '@') {
        directionsBlocked++;
    }
    // top right
    if (i > 0 && j < grid[i].size() - 1 && grid[i-1][j+1] == '@') {
        directionsBlocked++;
    }
    // bottom left
    if (i < grid.size() - 1 && j > 0 && grid[i+1][j-1] == '@') {
        directionsBlocked++;
    }
    // bottom right
    if (i < grid.size() - 1 &&  j < grid[i].size() - 1 && grid[i+1][j+1] == '@') {
        directionsBlocked++;
    }

    return directionsBlocked < 4;
}

int Part1(std::string input, bool debug=false) {
    std::vector<std::vector<char>> grid = parseFile(input);


    if (debug) {
        for (const auto& row : grid) {
            for (const auto& ch : row) {
                std::cout << ch;
            }
            std::cout << std::endl;
        }
    }

    int ans = 0;
    for (int y = 0; y < grid.size(); y++) {
        for (int x = 0; x < grid[y].size(); x++) {
            if (grid[y][x] == '@') {
                bool isAccessible = canRollOfPaperBeAccessed(grid, y, x);
                if (isAccessible) {
                    ans++;
                }
            }
        }
    }

    return ans;
}

int Part2(std::string input, bool debug=false) {
    std::vector<std::vector<char>> grid = parseFile(input);

    int ans = 0;
    bool removed = true;
    while (removed) {
        bool canRemove = false;
        for (int y = 0; y < grid.size(); y++) {
            for (int x = 0; x < grid[y].size(); x++) {
                if (grid[y][x] == '@') {
                    bool isAccessible = canRollOfPaperBeAccessed(grid, y, x);
                    if (isAccessible) {
                        grid[y][x] = '.';
                        ans++;
                        canRemove = true;
                    }
                }
            }
        }
        removed = canRemove;
    };

    if (debug) {
        for (const auto& row : grid) {
            for (const auto& ch : row) {
                std::cout << ch;
            }
            std::cout << std::endl;
        }
    }

    return ans;
}

int main() {
    printf("Day 04\n");
    printf("Tests  : Answer to Part 1 = %d\n", Part1("tests.txt", false));
    printf("Inputs : Answer to Part 1 = %d\n", Part1("inputs.txt", false));
    printf("Tests  : Answer to Part 2 = %d\n", Part2("tests.txt", false));
    printf("Inputs : Answer to Part 2 = %d\n", Part2("inputs.txt", false));
    return 0;
}