#pragma once

#include "OjApiClient.h"
#include "OjModels.h"

#include <QMainWindow>
#include <QProcess>
#include <QVector>

class QComboBox;
class QLineEdit;
class QLabel;
class QPlainTextEdit;
class QPushButton;
class QTableWidget;
class QTimer;

class MainWindow : public QMainWindow {
    Q_OBJECT

public:
    explicit MainWindow(QWidget* parent = nullptr);

private slots:
    void checkDocker();
    void buildRunnerImage();
    void startComposeStack();
    void stopComposeStack();
    void checkHealth();
    void checkReady();
    void refreshProblems();
    void seedDemoProblem();
    void submitCode();
    void fetchSubmissionFromInput();
    void pollCurrentSubmission();
    void explainCurrentSubmission();

    void onProbeFinished(const QString& name, bool ok, const QString& message);
    void onProblemsLoaded(const QVector<ProblemSummary>& problems);
    void onProblemCreated(const ProblemSummary& problem);
    void onTestCaseAdded();
    void onSubmissionCreated(const QString& submissionId);
    void onSubmissionLoaded(const SubmissionDetail& detail);
    void onExplanationLoaded(const Explanation& explanation);
    void onRequestFailed(const QString& action, const QString& message);

private:
    QWidget* buildEnvironmentTab();
    QWidget* buildProblemsTab();
    QWidget* buildSubmitTab();
    QWidget* buildResultTab();
    QWidget* buildLogsTab();

    void syncApiSettings();
    void runCommand(const QString& title, const QString& program, const QStringList& arguments);
    void appendLog(const QString& message);
    void setBadge(QLabel* label, const QString& text, const QString& color);
    void updateProblemsUi();
    void updateSubmissionUi(const SubmissionDetail& detail);
    QString selectedProblemId() const;
    QString detectProjectRoot() const;

    OjApiClient* api_ = nullptr;
    QString projectRoot_;
    QVector<ProblemSummary> problems_;
    QString currentSubmissionId_;
    int pendingSeedCases_ = 0;

    QLineEdit* baseUrlEdit_ = nullptr;
    QLineEdit* adminTokenEdit_ = nullptr;
    QLineEdit* projectRootEdit_ = nullptr;
    QLabel* dockerBadge_ = nullptr;
    QLabel* healthBadge_ = nullptr;
    QLabel* readyBadge_ = nullptr;

    QTableWidget* problemTable_ = nullptr;
    QComboBox* problemCombo_ = nullptr;
    QPlainTextEdit* sourceEdit_ = nullptr;
    QLineEdit* submissionIdEdit_ = nullptr;
    QLabel* verdictBadge_ = nullptr;
    QTableWidget* caseTable_ = nullptr;
    QPlainTextEdit* compileOutputEdit_ = nullptr;
    QPlainTextEdit* explanationEdit_ = nullptr;
    QPushButton* explainButton_ = nullptr;
    QPlainTextEdit* logEdit_ = nullptr;
    QTimer* pollTimer_ = nullptr;
};
