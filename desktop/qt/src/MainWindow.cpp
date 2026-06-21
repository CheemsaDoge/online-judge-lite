#include "MainWindow.h"

#include <QApplication>
#include <QComboBox>
#include <QDateTime>
#include <QDir>
#include <QFileInfo>
#include <QFormLayout>
#include <QGridLayout>
#include <QGroupBox>
#include <QHeaderView>
#include <QLabel>
#include <QLineEdit>
#include <QPlainTextEdit>
#include <QPushButton>
#include <QStandardPaths>
#include <QSplitter>
#include <QStatusBar>
#include <QTableWidget>
#include <QTableWidgetItem>
#include <QTabWidget>
#include <QTimer>
#include <QVBoxLayout>

namespace {

QTableWidgetItem* item(const QString& value)
{
    auto* tableItem = new QTableWidgetItem(value);
    tableItem->setFlags(tableItem->flags() & ~Qt::ItemIsEditable);
    return tableItem;
}

bool isFinalVerdict(const QString& verdict)
{
    return verdict == "AC" || verdict == "WA" || verdict == "TLE" || verdict == "MLE" ||
           verdict == "CE" || verdict == "RE" || verdict == "IE";
}

QString defaultSourceCode()
{
    return R"cpp(#include <bits/stdc++.h>
using namespace std;

int main() {
    ios::sync_with_stdio(false);
    cin.tie(nullptr);

    long long a, b;
    if (cin >> a >> b) {
        cout << a + b << '\n';
    }
    return 0;
}
)cpp";
}

QString resolveProgram(const QString& program)
{
    const auto fromPath = QStandardPaths::findExecutable(program);
    if (!fromPath.isEmpty()) {
        return fromPath;
    }
    if (program == "docker") {
        const auto dockerDesktopPath = QStringLiteral("C:/Program Files/Docker/Docker/resources/bin/docker.exe");
        if (QFileInfo::exists(dockerDesktopPath)) {
            return dockerDesktopPath;
        }
    }
    return program;
}

} // namespace

MainWindow::MainWindow(QWidget* parent)
    : QMainWindow(parent)
    , api_(new OjApiClient(this))
    , projectRoot_(detectProjectRoot())
    , pollTimer_(new QTimer(this))
{
    setWindowTitle("Online Judge Lite Desktop");
    resize(1180, 760);

    auto* tabs = new QTabWidget(this);
    tabs->addTab(buildEnvironmentTab(), "Environment");
    tabs->addTab(buildProblemsTab(), "Problems");
    tabs->addTab(buildSubmitTab(), "Submit");
    tabs->addTab(buildResultTab(), "Result");
    tabs->addTab(buildLogsTab(), "Logs");
    setCentralWidget(tabs);

    connect(api_, &OjApiClient::logMessage, this, &MainWindow::appendLog);
    connect(api_, &OjApiClient::probeFinished, this, &MainWindow::onProbeFinished);
    connect(api_, &OjApiClient::problemsLoaded, this, &MainWindow::onProblemsLoaded);
    connect(api_, &OjApiClient::problemCreated, this, &MainWindow::onProblemCreated);
    connect(api_, &OjApiClient::testCaseAdded, this, &MainWindow::onTestCaseAdded);
    connect(api_, &OjApiClient::submissionCreated, this, &MainWindow::onSubmissionCreated);
    connect(api_, &OjApiClient::submissionLoaded, this, &MainWindow::onSubmissionLoaded);
    connect(api_, &OjApiClient::explanationLoaded, this, &MainWindow::onExplanationLoaded);
    connect(api_, &OjApiClient::requestFailed, this, &MainWindow::onRequestFailed);
    connect(pollTimer_, &QTimer::timeout, this, &MainWindow::pollCurrentSubmission);
    pollTimer_->setInterval(1000);

    statusBar()->showMessage("API: http://localhost:18080");
}

QWidget* MainWindow::buildEnvironmentTab()
{
    auto* page = new QWidget(this);
    auto* layout = new QVBoxLayout(page);

    auto* settings = new QGroupBox("Runtime settings", page);
    auto* form = new QFormLayout(settings);
    baseUrlEdit_ = new QLineEdit("http://localhost:18080", settings);
    adminTokenEdit_ = new QLineEdit("dev-admin-token", settings);
    projectRootEdit_ = new QLineEdit(projectRoot_, settings);
    form->addRow("API base URL", baseUrlEdit_);
    form->addRow("Admin token", adminTokenEdit_);
    form->addRow("Project root", projectRootEdit_);
    layout->addWidget(settings);

    auto* grid = new QGridLayout();
    auto* dockerButton = new QPushButton("Check Docker", page);
    auto* buildButton = new QPushButton("Build Runner Image", page);
    auto* startButton = new QPushButton("Start Compose Stack", page);
    auto* stopButton = new QPushButton("Stop Compose Stack", page);
    auto* healthButton = new QPushButton("Check /healthz", page);
    auto* readyButton = new QPushButton("Check /readyz", page);

    dockerBadge_ = new QLabel("unknown", page);
    healthBadge_ = new QLabel("unknown", page);
    readyBadge_ = new QLabel("unknown", page);
    setBadge(dockerBadge_, "unknown", "#6b7280");
    setBadge(healthBadge_, "unknown", "#6b7280");
    setBadge(readyBadge_, "unknown", "#6b7280");

    grid->addWidget(dockerButton, 0, 0);
    grid->addWidget(dockerBadge_, 0, 1);
    grid->addWidget(buildButton, 1, 0);
    grid->addWidget(startButton, 2, 0);
    grid->addWidget(stopButton, 2, 1);
    grid->addWidget(healthButton, 3, 0);
    grid->addWidget(healthBadge_, 3, 1);
    grid->addWidget(readyButton, 4, 0);
    grid->addWidget(readyBadge_, 4, 1);
    grid->setColumnStretch(2, 1);
    layout->addLayout(grid);
    layout->addStretch(1);

    connect(dockerButton, &QPushButton::clicked, this, &MainWindow::checkDocker);
    connect(buildButton, &QPushButton::clicked, this, &MainWindow::buildRunnerImage);
    connect(startButton, &QPushButton::clicked, this, &MainWindow::startComposeStack);
    connect(stopButton, &QPushButton::clicked, this, &MainWindow::stopComposeStack);
    connect(healthButton, &QPushButton::clicked, this, &MainWindow::checkHealth);
    connect(readyButton, &QPushButton::clicked, this, &MainWindow::checkReady);

    return page;
}

QWidget* MainWindow::buildProblemsTab()
{
    auto* page = new QWidget(this);
    auto* layout = new QVBoxLayout(page);

    auto* toolbar = new QHBoxLayout();
    auto* refreshButton = new QPushButton("Refresh", page);
    auto* seedButton = new QPushButton("Seed A+B Demo", page);
    toolbar->addWidget(refreshButton);
    toolbar->addWidget(seedButton);
    toolbar->addStretch(1);
    layout->addLayout(toolbar);

    problemTable_ = new QTableWidget(0, 5, page);
    problemTable_->setHorizontalHeaderLabels({"Title", "Slug", "Time", "Memory", "ID"});
    problemTable_->horizontalHeader()->setSectionResizeMode(0, QHeaderView::Stretch);
    problemTable_->horizontalHeader()->setSectionResizeMode(1, QHeaderView::ResizeToContents);
    problemTable_->horizontalHeader()->setSectionResizeMode(2, QHeaderView::ResizeToContents);
    problemTable_->horizontalHeader()->setSectionResizeMode(3, QHeaderView::ResizeToContents);
    problemTable_->horizontalHeader()->setSectionResizeMode(4, QHeaderView::ResizeToContents);
    problemTable_->setSelectionBehavior(QAbstractItemView::SelectRows);
    layout->addWidget(problemTable_, 1);

    connect(refreshButton, &QPushButton::clicked, this, &MainWindow::refreshProblems);
    connect(seedButton, &QPushButton::clicked, this, &MainWindow::seedDemoProblem);

    return page;
}

QWidget* MainWindow::buildSubmitTab()
{
    auto* page = new QWidget(this);
    auto* layout = new QVBoxLayout(page);

    auto* toolbar = new QHBoxLayout();
    problemCombo_ = new QComboBox(page);
    auto* refreshButton = new QPushButton("Refresh Problems", page);
    auto* submitButton = new QPushButton("Submit C++17", page);
    toolbar->addWidget(new QLabel("Problem", page));
    toolbar->addWidget(problemCombo_, 1);
    toolbar->addWidget(refreshButton);
    toolbar->addWidget(submitButton);
    layout->addLayout(toolbar);

    sourceEdit_ = new QPlainTextEdit(page);
    sourceEdit_->setPlainText(defaultSourceCode());
    sourceEdit_->setTabStopDistance(sourceEdit_->fontMetrics().horizontalAdvance(' ') * 4);
    layout->addWidget(sourceEdit_, 1);

    connect(refreshButton, &QPushButton::clicked, this, &MainWindow::refreshProblems);
    connect(submitButton, &QPushButton::clicked, this, &MainWindow::submitCode);

    return page;
}

QWidget* MainWindow::buildResultTab()
{
    auto* page = new QWidget(this);
    auto* layout = new QVBoxLayout(page);

    auto* toolbar = new QHBoxLayout();
    submissionIdEdit_ = new QLineEdit(page);
    auto* fetchButton = new QPushButton("Fetch", page);
    explainButton_ = new QPushButton("Explain Failure", page);
    explainButton_->setEnabled(false);
    verdictBadge_ = new QLabel("no submission", page);
    setBadge(verdictBadge_, "no submission", "#6b7280");

    toolbar->addWidget(new QLabel("Submission ID", page));
    toolbar->addWidget(submissionIdEdit_, 1);
    toolbar->addWidget(fetchButton);
    toolbar->addWidget(explainButton_);
    toolbar->addWidget(verdictBadge_);
    layout->addLayout(toolbar);

    auto* splitter = new QSplitter(Qt::Vertical, page);
    caseTable_ = new QTableWidget(0, 5, splitter);
    caseTable_->setHorizontalHeaderLabels({"#", "Verdict", "Time ms", "Stdout", "Stderr"});
    caseTable_->horizontalHeader()->setSectionResizeMode(0, QHeaderView::ResizeToContents);
    caseTable_->horizontalHeader()->setSectionResizeMode(1, QHeaderView::ResizeToContents);
    caseTable_->horizontalHeader()->setSectionResizeMode(2, QHeaderView::ResizeToContents);
    caseTable_->horizontalHeader()->setSectionResizeMode(3, QHeaderView::Stretch);
    caseTable_->horizontalHeader()->setSectionResizeMode(4, QHeaderView::Stretch);

    compileOutputEdit_ = new QPlainTextEdit(splitter);
    compileOutputEdit_->setReadOnly(true);
    compileOutputEdit_->setPlaceholderText("Compile output");
    explanationEdit_ = new QPlainTextEdit(splitter);
    explanationEdit_->setReadOnly(true);
    explanationEdit_->setPlaceholderText("AI failure explanation");

    splitter->addWidget(caseTable_);
    splitter->addWidget(compileOutputEdit_);
    splitter->addWidget(explanationEdit_);
    splitter->setStretchFactor(0, 3);
    splitter->setStretchFactor(1, 1);
    splitter->setStretchFactor(2, 2);
    layout->addWidget(splitter, 1);

    connect(fetchButton, &QPushButton::clicked, this, &MainWindow::fetchSubmissionFromInput);
    connect(explainButton_, &QPushButton::clicked, this, &MainWindow::explainCurrentSubmission);

    return page;
}

QWidget* MainWindow::buildLogsTab()
{
    auto* page = new QWidget(this);
    auto* layout = new QVBoxLayout(page);
    logEdit_ = new QPlainTextEdit(page);
    logEdit_->setReadOnly(true);
    layout->addWidget(logEdit_, 1);
    return page;
}

void MainWindow::checkDocker()
{
    setBadge(dockerBadge_, "checking", "#2563eb");
    runCommand("docker version", "docker", {"version"});
}

void MainWindow::buildRunnerImage()
{
    runCommand("build runner image", "docker", {"build", "-t", "online-judge-lite-runner-cpp17:local", "docker/runner-cpp17"});
}

void MainWindow::startComposeStack()
{
    runCommand("compose up", "docker", {"compose", "up", "-d", "--build"});
}

void MainWindow::stopComposeStack()
{
    runCommand("compose down", "docker", {"compose", "down"});
}

void MainWindow::checkHealth()
{
    syncApiSettings();
    setBadge(healthBadge_, "checking", "#2563eb");
    api_->checkHealth();
}

void MainWindow::checkReady()
{
    syncApiSettings();
    setBadge(readyBadge_, "checking", "#2563eb");
    api_->checkReady();
}

void MainWindow::refreshProblems()
{
    syncApiSettings();
    api_->listProblems();
}

void MainWindow::seedDemoProblem()
{
    syncApiSettings();
    const auto stamp = QString::number(QDateTime::currentSecsSinceEpoch());
    pendingSeedCases_ = 2;
    api_->createProblem("A+B Demo " + stamp,
                        "a-plus-b-demo-" + stamp,
                        "Read two integers and print their sum.",
                        1000,
                        262144);
}

void MainWindow::submitCode()
{
    syncApiSettings();
    const auto problemId = selectedProblemId();
    if (problemId.isEmpty()) {
        appendLog("Select or seed a problem before submitting.");
        return;
    }
    api_->submit(problemId, sourceEdit_->toPlainText());
}

void MainWindow::fetchSubmissionFromInput()
{
    syncApiSettings();
    currentSubmissionId_ = submissionIdEdit_->text().trimmed();
    if (!currentSubmissionId_.isEmpty()) {
        api_->fetchSubmission(currentSubmissionId_);
    }
}

void MainWindow::pollCurrentSubmission()
{
    if (!currentSubmissionId_.isEmpty()) {
        api_->fetchSubmission(currentSubmissionId_);
    }
}

void MainWindow::explainCurrentSubmission()
{
    syncApiSettings();
    const auto submissionId = submissionIdEdit_->text().trimmed();
    if (!submissionId.isEmpty()) {
        api_->explainSubmission(submissionId);
    }
}

void MainWindow::onProbeFinished(const QString& name, bool ok, const QString& message)
{
    auto* badge = name == "healthz" ? healthBadge_ : readyBadge_;
    setBadge(badge, ok ? message : "failed", ok ? "#15803d" : "#b91c1c");
}

void MainWindow::onProblemsLoaded(const QVector<ProblemSummary>& problems)
{
    problems_ = problems;
    updateProblemsUi();
    appendLog(QString("Loaded %1 problem(s).").arg(problems_.size()));
}

void MainWindow::onProblemCreated(const ProblemSummary& problem)
{
    appendLog("Created problem: " + problem.title + " (" + problem.id + ")");
    if (pendingSeedCases_ > 0) {
        api_->addTestCase(problem.id, "1 2\n", "3\n", true);
        api_->addTestCase(problem.id, "1000000000 7\n", "1000000007\n", false);
    }
}

void MainWindow::onTestCaseAdded()
{
    appendLog("Added test case.");
    if (pendingSeedCases_ > 0) {
        --pendingSeedCases_;
    }
    if (pendingSeedCases_ == 0) {
        refreshProblems();
    }
}

void MainWindow::onSubmissionCreated(const QString& submissionId)
{
    currentSubmissionId_ = submissionId;
    submissionIdEdit_->setText(submissionId);
    setBadge(verdictBadge_, "PENDING", "#2563eb");
    explainButton_->setEnabled(false);
    explanationEdit_->clear();
    appendLog("Created submission: " + submissionId);
    pollTimer_->start();
}

void MainWindow::onSubmissionLoaded(const SubmissionDetail& detail)
{
    currentSubmissionId_ = detail.id;
    submissionIdEdit_->setText(detail.id);
    updateSubmissionUi(detail);
    if (isFinalVerdict(detail.verdict)) {
        pollTimer_->stop();
    }
}

void MainWindow::onExplanationLoaded(const Explanation& explanation)
{
    QStringList lines;
    lines << "Summary: " + explanation.summary;
    lines << "Likely cause: " + explanation.likelyCause;
    lines << "";
    lines << "Evidence:";
    for (const auto& value : explanation.evidence) {
        lines << "  - " + value;
    }
    lines << "";
    lines << "Suggestions:";
    for (const auto& value : explanation.suggestions) {
        lines << "  - " + value;
    }
    explanationEdit_->setPlainText(lines.join('\n'));
}

void MainWindow::onRequestFailed(const QString& action, const QString& message)
{
    statusBar()->showMessage(action + " failed: " + message, 5000);
    if (action == "healthz") {
        setBadge(healthBadge_, "failed", "#b91c1c");
    } else if (action == "readyz") {
        setBadge(readyBadge_, "failed", "#b91c1c");
    }
}

void MainWindow::syncApiSettings()
{
    api_->setBaseUrl(baseUrlEdit_->text());
    api_->setAdminToken(adminTokenEdit_->text());
    projectRoot_ = projectRootEdit_->text().trimmed();
}

void MainWindow::runCommand(const QString& title, const QString& program, const QStringList& arguments)
{
    syncApiSettings();
    auto* process = new QProcess(this);
    const auto executable = resolveProgram(program);
    process->setWorkingDirectory(projectRoot_);
    process->setProcessChannelMode(QProcess::MergedChannels);

    appendLog("$ " + executable + " " + arguments.join(' '));
    connect(process, &QProcess::readyRead, this, [this, process]() {
        appendLog(QString::fromLocal8Bit(process->readAll()));
    });
    connect(process, &QProcess::errorOccurred, this, [this, title](QProcess::ProcessError error) {
        appendLog(QString("%1 process error: %2").arg(title).arg(static_cast<int>(error)));
        if (title == "docker version") {
            setBadge(dockerBadge_, "failed", "#b91c1c");
        }
    });
    connect(process, &QProcess::finished, this, [this, process, title](int exitCode, QProcess::ExitStatus exitStatus) {
        appendLog(QString("%1 finished: exit=%2 status=%3").arg(title).arg(exitCode).arg(exitStatus));
        if (title == "docker version") {
            setBadge(dockerBadge_, exitCode == 0 ? "ok" : "failed", exitCode == 0 ? "#15803d" : "#b91c1c");
        }
        process->deleteLater();
    });

    process->start(executable, arguments);
}

void MainWindow::appendLog(const QString& message)
{
    if (!logEdit_) {
        return;
    }
    const auto stamp = QDateTime::currentDateTime().toString("HH:mm:ss");
    logEdit_->appendPlainText("[" + stamp + "] " + message.trimmed());
}

void MainWindow::setBadge(QLabel* label, const QString& text, const QString& color)
{
    label->setText(text);
    label->setAlignment(Qt::AlignCenter);
    label->setMinimumWidth(96);
    label->setStyleSheet("QLabel { color: white; background: " + color + "; border-radius: 4px; padding: 4px 8px; }");
}

void MainWindow::updateProblemsUi()
{
    problemTable_->setRowCount(problems_.size());
    problemCombo_->clear();
    for (int row = 0; row < problems_.size(); ++row) {
        const auto& problem = problems_[row];
        problemTable_->setItem(row, 0, item(problem.title));
        problemTable_->setItem(row, 1, item(problem.slug));
        problemTable_->setItem(row, 2, item(QString::number(problem.timeLimitMs) + " ms"));
        problemTable_->setItem(row, 3, item(QString::number(problem.memoryLimitKb) + " KB"));
        problemTable_->setItem(row, 4, item(problem.id));
        problemCombo_->addItem(problem.title + " (" + problem.slug + ")", problem.id);
    }
}

void MainWindow::updateSubmissionUi(const SubmissionDetail& detail)
{
    const auto color = detail.verdict == "AC" ? "#15803d" :
                       isFinalVerdict(detail.verdict) ? "#b91c1c" : "#2563eb";
    setBadge(verdictBadge_, detail.verdict, color);
    explainButton_->setEnabled(isFinalVerdict(detail.verdict) && detail.verdict != "AC");
    compileOutputEdit_->setPlainText(detail.compileOutput);

    caseTable_->setRowCount(detail.cases.size());
    for (int row = 0; row < detail.cases.size(); ++row) {
        const auto& result = detail.cases[row];
        caseTable_->setItem(row, 0, item(QString::number(result.caseIndex)));
        caseTable_->setItem(row, 1, item(result.verdict));
        caseTable_->setItem(row, 2, item(QString::number(result.timeMs)));
        caseTable_->setItem(row, 3, item(result.stdoutText));
        caseTable_->setItem(row, 4, item(result.stderrText));
    }
}

QString MainWindow::selectedProblemId() const
{
    if (!problemCombo_ || problemCombo_->currentIndex() < 0) {
        return {};
    }
    return problemCombo_->currentData().toString();
}

QString MainWindow::detectProjectRoot() const
{
    QStringList candidates;
    const auto appDir = QCoreApplication::applicationDirPath();
    candidates << appDir;
    candidates << QDir(appDir).absoluteFilePath("..");
#ifdef OJ_PROJECT_ROOT
    candidates << QString::fromUtf8(OJ_PROJECT_ROOT);
#endif
    candidates << QDir::currentPath();

    for (const auto& candidate : candidates) {
        const QDir dir(candidate);
        if (QFileInfo::exists(dir.absoluteFilePath("docker-compose.yml"))) {
            return dir.canonicalPath();
        }
    }
    return QDir::currentPath();
}
