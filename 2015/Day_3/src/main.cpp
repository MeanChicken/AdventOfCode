
#include <algorithm>
#include <fstream>
#include <iostream>
#include <string>
#include <sstream>
#include <vector>
#include <map>

struct coordinate
{
    int _x;
    int _y;

    coordinate(int x, int y)
    {
        _x = x;
        _y = y;
    }

    void move(char dir)
    {
        switch (dir)
        {
        case '<':
            _x--;
            break;

        case '>':
            _x++;
            break;
        case '^':
            _y++;
            break;
        case 'v':
            _y--;
            break;
        default:
            break;
        }
    }

    bool operator<(const coordinate &other) const
    {
        if (_x != other._x)
            return _x < other._x;

        return _y < other._y;
    }
};

int main()
{
    std::cout << "--- Day 3: Perfectly Spherical Houses in a Vacuum ---\n";

    std::ifstream MyReadFile("./../task/input.txt");

    // Amount of unique houses
    int uniqueHouses = 0;

    // Starting positions
    coordinate santaPosition = coordinate(0, 0);
    coordinate roboSantaPosition = coordinate(0, 0);
    bool santasTurn = true;

    // 2D-Array
    std::map<coordinate, bool> streetMap;

    while (MyReadFile.peek() != -1)
    {
        // Current position of turned based santa
        coordinate pos = santasTurn ? santaPosition : roboSantaPosition;
        
        // Read incoming step
        char currentChar = char(MyReadFile.get());
        
        
        // Check if we have been here before
        if (streetMap[pos] == true)
        {
            std::cout << "Found a double at: " << pos._y << ":" << pos._x << std::endl;
        }
        else
        {
            // Saving the position
            streetMap[pos] = true;
            uniqueHouses++;
            std::cout << "House Counter: " << uniqueHouses << std::endl;
        }
        
        // Move to another house
        if(santasTurn) {
            santaPosition.move(currentChar);            
        } else {
            roboSantaPosition.move(currentChar);
        }

        // Set to inverse
        santasTurn = !santasTurn;
    }

    std::cout << "Final house count: " << uniqueHouses << std::endl;
    return 0;
}