#include <iostream>
#include <fstream>
#include <string>
#include <vector>

struct command {
    char direction;
    int distance;
};

// Function to read commands from a file and return a vector of command structs
std::vector<command> parseFile(std::string filePath) {
    std::vector<command> commands; 
    std::ifstream file(filePath);
    if (file.is_open()) {
        std::string line;
        while (std::getline(file, line)) {
            command cmd;
            cmd.direction = line[0];
            cmd.distance = std::stoi(line.substr(1));
            commands.push_back(cmd); //append the command to the vector
        }
        file.close();
    }
    return commands;
}

// count number of times the dial returns to 0 after processing all commands
int Part1(int dialPosition, std::string input) {
    std::vector<command> commands = parseFile(input);

    int zeroPositionCount = 0; 

    for (const auto& cmd : commands) {
        switch (cmd.direction) {
            case 'R':
                dialPosition = (dialPosition + cmd.distance) % 100;
                break;
            case 'L':
                dialPosition = ((dialPosition - cmd.distance) % 100 + 100) % 100;
                break;
        }
        if (dialPosition == 0) {
            zeroPositionCount++;
        }
    }
    return zeroPositionCount;
}

// count number of times the dial passes through 0 while processing all commands
int Part2(int dialPosition, std::string input) {
    std::vector<command> commands = parseFile(input);

    int zeroPositionCount = 0; 

    for (const auto& cmd : commands) {
        switch (cmd.direction) {
            case 'R':
                zeroPositionCount += (dialPosition + cmd.distance) / 100; // count how many times we pass through 0
                dialPosition = (dialPosition + cmd.distance) % 100;
                break;
            case 'L':
                zeroPositionCount += ((100 - dialPosition) % 100 + cmd.distance) / 100; // count how many times we pass through 0
                dialPosition = ((dialPosition - cmd.distance) % 100 + 100) % 100;
                break;
        }
    }
    return zeroPositionCount;
}

int main() {
    std::cout << "Day 01" << std::endl;
    std::cout << "Tests  : Answer to Part 1 = " << Part1(50, "tests.txt") << std::endl;
    std::cout << "Inputs : Answer to Part 1 = " << Part1(50, "inputs.txt") << std::endl;
    std::cout << "Tests  : Answer to Part 2 = " << Part2(50, "tests.txt") << std::endl;
    std::cout << "Inputs : Answer to Part 2 = " << Part2(50, "inputs.txt") << std::endl;
    return 0;
}