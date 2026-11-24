
#include <iostream>
#include <fstream>
using namespace std;

int main()
{
    cout << "--- Day 1: Not Quite Lisp ---\n";

    int charCounter = 1;
    int currentFloor = 0;
    int currentChar;
    int firstBasementIndex = -1;

    // Read from the text file
    ifstream MyReadFile("./../task/input.txt");

    // Consume all charachters from the stream
    while (MyReadFile.peek() != -1)
    {
        currentChar = MyReadFile.get();
        if (char(currentChar) == '(')
        {
            // Go up a floor
            currentFloor++;
        }
        else if (char(currentChar) == ')')
        {
            // Go down a floor
            currentFloor--;
        }

        // Part 2 - Basement check
        if (currentFloor < 0 && firstBasementIndex == -1)
        {
            cout << "Basement hit at: " << charCounter << endl;
            firstBasementIndex = charCounter;
        }

        // Increase char counter
        charCounter++;
    }

    // Close the file
    MyReadFile.close();

    // Print results
    cout << "Final floor: " << currentFloor << endl;

    return 0;
}
