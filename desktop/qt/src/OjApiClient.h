#pragma once

#include "OjModels.h"

#include <QJsonObject>
#include <QNetworkAccessManager>
#include <QObject>
#include <QString>

#include <functional>

class QNetworkReply;

class OjApiClient : public QObject {
    Q_OBJECT

public:
    explicit OjApiClient(QObject* parent = nullptr);

    void setBaseUrl(const QString& baseUrl);
    void setAdminToken(const QString& adminToken);

    QString baseUrl() const;

    void checkHealth();
    void checkReady();
    void listProblems();
    void createProblem(const QString& title,
                       const QString& slug,
                       const QString& description,
                       int timeLimitMs,
                       int memoryLimitKb);
    void addTestCase(const QString& problemId,
                     const QString& input,
                     const QString& expectedOutput,
                     bool isSample);
    void submit(const QString& problemId, const QString& sourceCode);
    void fetchSubmission(const QString& submissionId);
    void explainSubmission(const QString& submissionId);

signals:
    void logMessage(const QString& message);
    void probeFinished(const QString& name, bool ok, const QString& message);
    void problemsLoaded(const QVector<ProblemSummary>& problems);
    void problemCreated(const ProblemSummary& problem);
    void testCaseAdded();
    void submissionCreated(const QString& submissionId);
    void submissionLoaded(const SubmissionDetail& detail);
    void explanationLoaded(const Explanation& explanation);
    void requestFailed(const QString& action, const QString& message);

private:
    using JsonHandler = std::function<void(const QJsonObject&)>;

    QUrl urlFor(const QString& path) const;
    QNetworkRequest requestFor(const QString& path, bool admin = false) const;
    void getJson(const QString& action, const QString& path, JsonHandler handler, bool admin = false);
    void postJson(const QString& action,
                  const QString& path,
                  const QJsonObject& body,
                  JsonHandler handler,
                  bool admin = false);
    void handleReply(const QString& action, QNetworkReply* reply, JsonHandler handler);
    void fail(const QString& action, const QString& message);

    QNetworkAccessManager network_;
    QString baseUrl_ = "http://localhost:18080";
    QString adminToken_ = "dev-admin-token";
};
