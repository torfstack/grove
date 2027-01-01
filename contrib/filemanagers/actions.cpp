#include "helper.h"
#include <KAbstractFileItemActionPlugin>
#include <KFileItemListProperties>
#include <KPluginFactory>
#include <QAction>
#include <QCoreApplication>
#include <QIcon>
#include <QTimer>
#include <QWidget>

class GroveActions : public KAbstractFileItemActionPlugin
{
    Q_OBJECT
public:
    GroveActions(QObject *parent, const QVariantList &) : KAbstractFileItemActionPlugin(parent) {}

    QList<QAction *> actions(const KFileItemListProperties &items, QWidget *parent) override
    {
        const auto urls = items.urlList();
        if (urls.size() != 1)
            return {};
        const auto path = localPath(urls.first());
        if (path.isEmpty())
            return {};
        const QJsonArray paths{path};
        QProcess query;
        startHelper(&query, {{"paths", paths}});
        if (!query.waitForFinished(250) || query.exitCode() != 0)
            return {};
        auto badge = QJsonDocument::fromJson(query.readAllStandardOutput()).object().value(path).toObject();
        if (badge.isEmpty())
            return {};
        QList<QAction *> list;
        auto add = [&](const QString &id, const QString &title) {
            const auto label = QStringLiteral("%1 · %2 (%3)").arg(title).arg(badge["account"].toInt()).arg(badge["status"].toString());
            auto *action = new QAction(QIcon::fromTheme(badge["icon"].toString()), label, parent);
            connect(action, &QAction::triggered, qApp, [id, badge, paths]() {
                auto *process = new QProcess(qApp);
                connect(process, qOverload<int, QProcess::ExitStatus>(&QProcess::finished), process, &QObject::deleteLater);
                connect(process, &QProcess::errorOccurred, process, &QObject::deleteLater);
                QTimer::singleShot(badge.contains("shortcut") ? 50000 : 10000, process, &QProcess::kill);
                startHelper(process, {{"paths", paths}, {"action", id}, {"account", badge["account"]}, {"key", badge["key"]}, {"shortcut", badge["shortcut"]}});
            });
            list.append(action);
        };
        add("status", tr("Open Grove status"));
        if (badge.contains("shortcut")) {
            add("open-shared", tr("Open shared folder in Google Drive"));
            if (badge["canSync"].toBool() && !badge["sharedWrites"].toBool()) {
                if (badge["offline"].toBool())
                    add("stop-offline", tr("Stop syncing shared folder"));
                else
                    add("keep-offline", tr("Keep shared folder offline"));
            }
        }
        if (badge["canSync"].toBool())
            add("sync", tr("Sync Grove account now"));
        return list;
    }
};
K_PLUGIN_CLASS_WITH_JSON(GroveActions, "actions.json")
#include "actions.moc"
