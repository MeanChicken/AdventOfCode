#include <algorithm>
#include <fstream>
#include <iostream>
#include <string>
#include <sstream>

int calculateWrappingPaper(int lenght, int width, int height)
{
    int side1 = lenght * width;
    int side2 = width * height;
    int side3 = height * lenght;

    int smalletsSide = std::min({side1, side2, side3});

    return ((2 * side1) + (2 * side2) + (2 * side3)) + smalletsSide;
}

int calculateRibbon(int lenght, int width, int height)
{
    int side1 = (2 * lenght) + (2 * height);
    int side2 = (2 * width) + (2 * height);
    int side3 = (2 * lenght) + (2 * width);

    int smalletsSide = std::min({side1, side2, side3});
    int volume = lenght * width * height;

    return smalletsSide + volume;
}

int main()
{
    std::cout << "--- Day 2: I Was Told There Would Be No Math ---\n";
    std::ifstream MyReadFile("./../task/input.txt");

    std::string myText;
    int length, width, height;
    char separator;
    int totalWrappingPaper = 0;
    int totalRibonLenght = 0;

    while (getline(MyReadFile, myText))
    {
        std::stringstream ss(myText);

        ss >> length >> separator >> width >> separator >> height;

        int paperResult = calculateWrappingPaper(length, width, height);
        int ribbonResult = calculateRibbon(length, width, height);

        totalWrappingPaper += paperResult;
        totalRibonLenght += ribbonResult;
    }

    std::cout << "Total wrapping paper: " << totalWrappingPaper << std::endl;
    std::cout << "Total ribbon lenght: " << totalRibonLenght << std::endl;
    return 0;
}
