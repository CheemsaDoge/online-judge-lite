#pragma once

#include <QJsonObject>
#include <QString>
#include <QStringList>
#include <QVector>

struct ProblemSummary {
    QString id;
    QString title;
    QString slug;
    int timeLimitMs = 0;
    int memoryLimitKb = 0;
};

struct SubmissionCaseResult {
    int caseIndex = 0;
    QString verdict;
    int timeMs = 0;
    QString stdoutText;
    QString stderrText;
};

struct SubmissionDetail {
    QString id;
    QString problemId;
    QString language;
    QString verdict;
    QString compileOutput;
    int maxTimeMs = 0;
    QVector<SubmissionCaseResult> cases;
};

struct Explanation {
    QString summary;
    QString likelyCause;
    QStringList evidence;
    QStringList suggestions;
};

ProblemSummary parseProblem(const QJsonObject& object);
QVector<ProblemSummary> parseProblemList(const QJsonObject& root);
SubmissionDetail parseSubmissionDetail(const QJsonObject& root);
Explanation parseExplanation(const QJsonObject& root);
