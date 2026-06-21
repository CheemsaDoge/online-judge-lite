#include "MainWindow.h"

#include <QApplication>

int main(int argc, char* argv[])
{
    QApplication app(argc, argv);
    QApplication::setApplicationName("Online Judge Lite Desktop");
    QApplication::setOrganizationName("Online Judge Lite");

    MainWindow window;
    window.show();

    return QApplication::exec();
}
