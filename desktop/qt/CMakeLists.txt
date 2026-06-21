cmake_minimum_required(VERSION 3.21)

project(OnlineJudgeLiteDesktop VERSION 0.1.0 LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_AUTOMOC ON)

find_package(Qt6 REQUIRED COMPONENTS Widgets Network Test)

add_library(oj_desktop_core
    src/OjModels.cpp
)

target_include_directories(oj_desktop_core
    PUBLIC
        ${CMAKE_CURRENT_SOURCE_DIR}/src
)

target_link_libraries(oj_desktop_core
    PUBLIC
        Qt6::Core
)

add_executable(oj-lite-desktop
    src/main.cpp
    src/MainWindow.cpp
    src/MainWindow.h
    src/OjApiClient.cpp
    src/OjApiClient.h
)

target_link_libraries(oj-lite-desktop
    PRIVATE
        oj_desktop_core
        Qt6::Widgets
        Qt6::Network
)

target_compile_definitions(oj-lite-desktop
    PRIVATE
        OJ_PROJECT_ROOT="${CMAKE_CURRENT_SOURCE_DIR}/../.."
)

enable_testing()

add_executable(oj_desktop_tests
    tests/OjModelsTest.cpp
)

target_link_libraries(oj_desktop_tests
    PRIVATE
        oj_desktop_core
        Qt6::Test
)

add_test(NAME oj_desktop_tests COMMAND oj_desktop_tests)
