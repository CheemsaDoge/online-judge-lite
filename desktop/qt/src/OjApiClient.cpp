#include "OjApiClient.h"

#include <QJsonDocument>
#include <QNetworkReply>
#include <QNetworkRequest>
#include <QUrl>

OjApiClient::OjApiClient(QObject* parent)
    : QObject(parent)
{
}

void OjApiClient::setBaseUrl(const QString& baseUrl)
{
    baseUrl_ = baseUrl.trimmed();
    while (baseUrl_.endsWith('/')) {
        baseUrl_.chop(1);
    }
}

void OjApiClient::setAdminToken(const QString& adminToken)
{
    adminToken_ = adminToken.trimmed();
}

QString OjApiClient::baseUrl() const
{
    return baseUrl_;
}

void OjApiClient::checkHealth()
{
    getJson("healthz", "/healthz", [this](const QJsonObject& root) {
        emit probeFinished("healthz", true, root.value("status").toString("ok"));
    });
}

void OjApiClient::checkReady()
{
    getJson("readyz", "/readyz", [this](const QJsonObject& root) {
        emit probeFinished("readyz", true, root.value("status").toString("ready"));
    });
}

void OjApiClient::listProblems()
{
    getJson("list problems", "/api/problems", [this](const QJsonObject& root) {
        emit problemsLoaded(parseProblemList(root));
    });
}

void OjApiClient::createProblem(const QString& title,
                                const QString& slug,
                                const QString& description,
                                int timeLimitMs,
                                int memoryLimitKb)
{
    QJsonObject body;
    body.insert("title", title);
    body.insert("slug", slug);
    body.insert("description", description);
    body.insert("time_limit_ms", timeLimitMs);
    body.insert("memory_limit_kb", memoryLimitKb);

    postJson("create problem", "/api/admin/problems", body, [this](const QJsonObject& root) {
        emit problemCreated(parseProblem(root));
    }, true);
}

void OjApiClient::addTestCase(const QString& problemId,
                              const QString& input,
                              const QString& expectedOutput,
                              bool isSample)
{
    QJsonObject body;
    body.insert("input", input);
    body.insert("expected_output", expectedOutput);
    body.insert("is_sample", isSample);

    postJson("add test case", "/api/admin/problems/" + problemId + "/cases", body, [this](const QJsonObject&) {
        emit testCaseAdded();
    }, true);
}

void OjApiClient::submit(const QString& problemId, const QString& sourceCode)
{
    QJsonObject body;
    body.insert("problem_id", problemId);
    body.insert("language", "cpp17");
    body.insert("source_code", sourceCode);

    postJson("create submission", "/api/submissions", body, [this](const QJsonObject& root) {
        emit submissionCreated(root.value("id").toString());
    });
}

void OjApiClient::fetchSubmission(const QString& submissionId)
{
    getJson("fetch submission", "/api/submissions/" + submissionId, [this](const QJsonObject& root) {
        emit submissionLoaded(parseSubmissionDetail(root));
    });
}

void OjApiClient::explainSubmission(const QString& submissionId)
{
    postJson("explain submission", "/api/submissions/" + submissionId + "/explain", {}, [this](const QJsonObject& root) {
        emit explanationLoaded(parseExplanation(root));
    });
}

QUrl OjApiClient::urlFor(const QString& path) const
{
    return QUrl(baseUrl_ + path);
}

QNetworkRequest OjApiClient::requestFor(const QString& path, bool admin) const
{
    QNetworkRequest request(urlFor(path));
    request.setHeader(QNetworkRequest::ContentTypeHeader, "application/json");
    request.setRawHeader("Accept", "application/json");
    if (admin && !adminToken_.isEmpty()) {
        request.setRawHeader("X-Admin-Token", adminToken_.toUtf8());
    }
    return request;
}

void OjApiClient::getJson(const QString& action, const QString& path, JsonHandler handler, bool admin)
{
    emit logMessage("GET " + urlFor(path).toString());
    auto* reply = network_.get(requestFor(path, admin));
    connect(reply, &QNetworkReply::finished, this, [this, action, reply, handler = std::move(handler)]() {
        handleReply(action, reply, handler);
    });
}

void OjApiClient::postJson(const QString& action,
                           const QString& path,
                           const QJsonObject& body,
                           JsonHandler handler,
                           bool admin)
{
    emit logMessage("POST " + urlFor(path).toString());
    const auto payload = QJsonDocument(body).toJson(QJsonDocument::Compact);
    auto* reply = network_.post(requestFor(path, admin), payload);
    connect(reply, &QNetworkReply::finished, this, [this, action, reply, handler = std::move(handler)]() {
        handleReply(action, reply, handler);
    });
}

void OjApiClient::handleReply(const QString& action, QNetworkReply* reply, JsonHandler handler)
{
    reply->deleteLater();

    const auto status = reply->attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
    const auto payload = reply->readAll();
    const auto document = QJsonDocument::fromJson(payload);
    const auto root = document.object();

    if (reply->error() != QNetworkReply::NoError || status < 200 || status >= 300) {
        const auto backendError = root.value("error").toString();
        const auto message = backendError.isEmpty() ? reply->errorString() : backendError;
        fail(action, QString("HTTP %1: %2").arg(status).arg(message));
        return;
    }

    if (!payload.isEmpty() && !document.isObject()) {
        fail(action, "response is not a JSON object");
        return;
    }

    handler(root);
}

void OjApiClient::fail(const QString& action, const QString& message)
{
    emit logMessage("ERROR " + action + ": " + message);
    emit requestFailed(action, message);
}
