#include <iostream>
#include <fstream>
#include <string>
#include <vector>

bool checkString(const std::string str)
{
    // Vovel check
    int vovelCount = 0;
    const std::string vowels = "aeiou";

    // Duplicate letter check
    char currentLetter = '\0';
    char previousLetter = '\0';
    bool duplicateLetter = false;

    // Naughty substrings
    std::string naughtySubstrings[] = {"ab", "cd", "pq", "xy"};


    for (size_t i = 0; i < str.length(); i++)
    {
        currentLetter = str[i];

        if (vowels.find(currentLetter) != std::string::npos)
        {
            vovelCount++;
        }

        if (currentLetter == previousLetter)
        {
            duplicateLetter = true;
        }
        previousLetter = str[i];
    }

    if (vovelCount < 3 || !duplicateLetter)
    {
        return false;
    }

    for (size_t i = 0; i < std::size(naughtySubstrings); i++)
    {

        if (str.find(naughtySubstrings[i]) != std::string::npos)
        {
            return false;
        }
    }

    // Return a good string
    return true;
}

int main()
{

    std::ifstream MyReadFile("./../task/input.txt");

    std::string str;
    int count = 0;

    while (std::getline(MyReadFile, str))
    {
        bool result = checkString(str);

        if (result)
        {
            count++;
        }
    }

    std::cout << "Success: " << count << std::endl;
    return 0;
}