#include "OjModels.h"

#include <QJsonDocument>
#include <QTest>

class OjModelsTest : public QObject {
    Q_OBJECT

private slots:
    void parsesProblemList();
    void parsesSubmissionDetail();
};

void OjModelsTest::parsesProblemList()
{
    const auto doc = QJsonDocument::fromJson(R"json({
        "problems": [
            {
                "id": "p1",
                "title": "A+B Problem",
                "slug": "a-plus-b",
                "time_limit_ms": 1000,
                "memory_limit_kb": 262144
            }
        ]
    })json");

    const auto problems = parseProblemList(doc.object());

    QCOMPARE(problems.size(), 1);
    QCOMPARE(problems[0].id, QString("p1"));
    QCOMPARE(problems[0].title, QString("A+B Problem"));
    QCOMPARE(problems[0].slug, QString("a-plus-b"));
    QCOMPARE(problems[0].timeLimitMs, 1000);
    QCOMPARE(problems[0].memoryLimitKb, 262144);
}

void OjModelsTest::parsesSubmissionDetail()
{
    const auto doc = QJsonDocument::fromJson(R"json({
        "submission": {
            "id": "s1",
            "problem_id": "p1",
            "language": "cpp17",
            "verdict": "WA",
            "compile_output": "warning",
            "max_time_ms": 12
        },
        "cases": [
            {
                "case_index": 1,
                "verdict": "WA",
                "time_ms": 12,
                "stdout": "3",
                "stderr": ""
            }
        ]
    })json");

    const auto detail = parseSubmissionDetail(doc.object());

    QCOMPARE(detail.id, QString("s1"));
    QCOMPARE(detail.problemId, QString("p1"));
    QCOMPARE(detail.language, QString("cpp17"));
    QCOMPARE(detail.verdict, QString("WA"));
    QCOMPARE(detail.compileOutput, QString("warning"));
    QCOMPARE(detail.maxTimeMs, 12);
    QCOMPARE(detail.cases.size(), 1);
    QCOMPARE(detail.cases[0].caseIndex, 1);
    QCOMPARE(detail.cases[0].verdict, QString("WA"));
    QCOMPARE(detail.cases[0].timeMs, 12);
    QCOMPARE(detail.cases[0].stdoutText, QString("3"));
}

QTEST_MAIN(OjModelsTest)

#include "OjModelsTest.moc"
