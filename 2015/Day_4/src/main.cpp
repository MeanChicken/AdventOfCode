#include <string>
#include <fstream>
#include <iomanip>
#include <iostream>
#include <openssl/md5.h>
#include <sstream>


// Function to print the MD5 hash in hexadecimal format
void print_MD5(unsigned char *md, long size = MD5_DIGEST_LENGTH)
{
    for (int i = 0; i < size; i++)
    {
        std::cout << std::hex << std::setw(2) << std::setfill('0') << (int)md[i];
    }
    std::cout << std::endl;
}

std::string computeMD5FromString(const std::string &str)
{
    unsigned char result[MD5_DIGEST_LENGTH];

    MD5((const unsigned char *)str.c_str(), str.length(), result);

    std::stringstream ss;

    for (int i = 0; i < MD5_DIGEST_LENGTH; i++)
    {
        ss << std::hex << std::setw(2)
           << std::setfill('0') << (int)result[i];
    }

    return ss.str();
}
int main()
{
    std::string inputString = "yzbqklnj";
    int number = 1;

    int matchingKey = 0;

    std::string secretKeyTest = inputString + std::to_string(number);
    while (matchingKey == 0)
    {

        secretKeyTest = inputString + std::to_string(number);
        std::string result = computeMD5FromString(secretKeyTest);
        if (result.rfind("000000", 0) == 0) // Adjust 0's depending on task
        {
            std::cout << "Found at : " << number << std::endl;
            matchingKey = number;
            return 1;
        }
        else
        {

            number = number + 1;
        }

        //std::cout << secretKeyTest << " -> " << result << std::endl;
    }
    return 0;
}
