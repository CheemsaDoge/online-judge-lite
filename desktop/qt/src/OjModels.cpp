#include "OjModels.h"

#include <QJsonArray>
#include <QJsonValue>

namespace {

QStringList stringListFromJson(const QJsonValue& value)
{
    QStringList result;
    for (const auto& item : value.toArray()) {
        result.push_back(item.toString());
    }
    return result;
}

SubmissionCaseResult parseCaseResult(const QJsonObject& object)
{
    SubmissionCaseResult result;
    result.caseIndex = object.value("case_index").toInt();
    result.verdict = object.value("verdict").toString();
    result.timeMs = object.value("time_ms").toInt();
    result.stdoutText = object.value("stdout").toString();
    result.stderrText = object.value("stderr").toString();
    return result;
}

} // namespace

ProblemSummary parseProblem(const QJsonObject& object)
{
    ProblemSummary problem;
    problem.id = object.value("id").toString();
    problem.title = object.value("title").toString();
    problem.slug = object.value("slug").toString();
    problem.timeLimitMs = object.value("time_limit_ms").toInt();
    problem.memoryLimitKb = object.value("memory_limit_kb").toInt();
    return problem;
}

QVector<ProblemSummary> parseProblemList(const QJsonObject& root)
{
    QVector<ProblemSummary> problems;
    for (const auto& value : root.value("problems").toArray()) {
        problems.push_back(parseProblem(value.toObject()));
    }
    return problems;
}

SubmissionDetail parseSubmissionDetail(const QJsonObject& root)
{
    const auto submission = root.value("submission").toObject();

    SubmissionDetail detail;
    detail.id = submission.value("id").toString();
    detail.problemId = submission.value("problem_id").toString();
    detail.language = submission.value("language").toString();
    detail.verdict = submission.value("verdict").toString();
    detail.compileOutput = submission.value("compile_output").toString();
    detail.maxTimeMs = submission.value("max_time_ms").toInt();

    for (const auto& value : root.value("cases").toArray()) {
        detail.cases.push_back(parseCaseResult(value.toObject()));
    }

    return detail;
}

Explanation parseExplanation(const QJsonObject& root)
{
    Explanation explanation;
    explanation.summary = root.value("summary").toString();
    explanation.likelyCause = root.value("likely_cause").toString();
    explanation.evidence = stringListFromJson(root.value("evidence"));
    explanation.suggestions = stringListFromJson(root.value("suggestions"));
    return explanation;
}
