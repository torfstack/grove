#include <QCoreApplication>
#include <QPluginLoader>
#include <QDebug>

int main(int argc, char **argv)
{
    QCoreApplication app(argc, argv);
    for (int i = 1; i < argc; ++i) {
        QPluginLoader plugin(QString::fromLocal8Bit(argv[i]));
        if (!plugin.instance()) {
            qCritical() << plugin.errorString();
            return 1;
        }
    }
}
