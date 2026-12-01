#include <iostream>
#include <fstream>
#include <string>
#include <vector>
#include <sstream>

struct Light
{
    int _brightness;

    Light(int brightness = 0)
    {
        _brightness = brightness;
    }

    void increase()
    {
        _brightness++;
    }

    void decrease()
    {
        if (_brightness == 0)
            return;
        _brightness--;
    }

    void toggle()
    {
        _brightness += 2;
    }
};

int main()
{
    std::ifstream MyReadFile("./../task/input.txt");
    std::string str;

    static Light lights[1000][1000] = {};

    while (std::getline(MyReadFile, str))
    {
        std::stringstream ss(str);
        std::string word;
        std::vector<std::string> words;

        while (ss >> word)
        {
            words.push_back(word);
        }

        // Toggle
        int x1, x2, y1, y2;
        char separator;
        int operation;

        if (words.size() == 4)
        {
            std::stringstream ss1(words[1]);
            std::stringstream ss2(words[3]);

            ss1 >> x1 >> separator >> y1;
            ss2 >> x2 >> separator >> y2;

            operation = 0;
        }
        else
        {
            std::stringstream ss1(words[2]);
            std::stringstream ss2(words[4]);

            ss1 >> x1 >> separator >> y1;
            ss2 >> x2 >> separator >> y2;

            operation = words[1] == "on" ? 1 : 2;
        }

        for (size_t i = x1; i <= x2; i++)
        {
            for (size_t j = y1; j <= y2; j++)
            {
                switch (operation)
                {
                case 0: // Toggle
                    lights[i][j].toggle();
                    break;
                case 1: // On
                    lights[i][j].increase();
                    break;
                case 2: // Toggle
                    lights[i][j].decrease();
                    break;
                default:
                    std::cout << "Strange operation" << std::endl;
                    break;
                }
            }
        }
    }
    int sum = 0;
    for (size_t i = 0; i < std::size(lights); i++)
    {
        for (size_t j = 0; j < std::size(lights[i]); j++)
        {
            sum += lights[i][j]._brightness;
        }
    }
    std::cout << "Total brightness: " << sum << std::endl;
}