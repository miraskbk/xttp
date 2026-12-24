cmake_minimum_required(VERSION 3.23)
project(xttp)

set(CMAKE_CXX_STANDARD 23)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

add_executable(xttp

        src/main.cpp)


target_sources(xttp
        PRIVATE
        src/main.cpp

)


