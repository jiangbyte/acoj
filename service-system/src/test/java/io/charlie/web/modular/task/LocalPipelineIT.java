package io.charlie.web.modular.task;

import cn.dev33.satoken.stp.StpUtil;
import com.baomidou.mybatisplus.core.conditions.query.LambdaQueryWrapper;
import io.charlie.Application;
import io.charlie.cores.result.Result;
import io.charlie.web.modular.data.judgecase.entity.DataJudgeCase;
import io.charlie.web.modular.data.judgecase.mapper.DataJudgeCaseMapper;
import io.charlie.web.modular.data.library.entity.DataLibrary;
import io.charlie.web.modular.data.library.mapper.DataLibraryMapper;
import io.charlie.web.modular.data.library.param.BatchLibraryQueryParam;
import io.charlie.web.modular.data.contest.entity.DataContest;
import io.charlie.web.modular.data.contest.entity.DataContestParticipant;
import io.charlie.web.modular.data.contest.entity.DataContestProblem;
import io.charlie.web.modular.data.contest.mapper.DataContestMapper;
import io.charlie.web.modular.data.contest.mapper.DataContestParticipantMapper;
import io.charlie.web.modular.data.contest.mapper.DataContestProblemMapper;
import io.charlie.web.modular.data.problem.entity.DataProblem;
import io.charlie.web.modular.data.problem.mapper.DataProblemMapper;
import io.charlie.web.modular.data.progress.entity.DataProgress;
import io.charlie.web.modular.data.progress.mapper.DataProgressMapper;
import io.charlie.web.modular.data.relation.set.entity.DataSetProblem;
import io.charlie.web.modular.data.relation.set.mapper.DataSetProblemMapper;
import io.charlie.web.modular.data.reports.entity.TaskReports;
import io.charlie.web.modular.data.reports.mapper.TaskReportsMapper;
import io.charlie.web.modular.data.set.entity.DataSet;
import io.charlie.web.modular.data.set.mapper.DataSetMapper;
import io.charlie.web.modular.data.similarity.controller.TaskSimilarityController;
import io.charlie.web.modular.data.similarity.entity.TaskSimilarity;
import io.charlie.web.modular.data.similarity.mapper.TaskSimilarityMapper;
import io.charlie.web.modular.data.solved.entity.DataSolved;
import io.charlie.web.modular.data.solved.mapper.DataSolvedMapper;
import io.charlie.web.modular.data.submit.controller.DataSubmitController;
import io.charlie.web.modular.data.submit.entity.DataSubmit;
import io.charlie.web.modular.data.submit.mapper.DataSubmitMapper;
import io.charlie.web.modular.data.submit.param.DataSubmitExeParam;
import io.charlie.web.modular.data.submit.param.DataSubmitIdParam;
import io.charlie.web.modular.data.submit.service.DataSubmitService;
import io.charlie.web.modular.sys.relation.entity.SysUserRole;
import io.charlie.web.modular.sys.relation.mapper.SysUserRoleMapper;
import io.charlie.web.modular.sys.user.entity.SysUser;
import io.charlie.web.modular.sys.user.mapper.SysUserMapper;
import io.charlie.web.modular.task.judge.dto.JudgeSubmitDto;
import io.charlie.web.modular.task.judge.enums.JudgeStatus;
import io.charlie.web.modular.task.judge.handle.JudgeHandleMessage;
import io.charlie.web.modular.task.judge.mq.JudgeQueueProperties;
import io.charlie.web.modular.task.similarity.dto.SimilarityProgressDto;
import io.charlie.web.modular.task.similarity.dto.SimilaritySubmitDto;
import io.charlie.web.modular.task.similarity.enums.SimilarityExecStatus;
import io.charlie.web.modular.task.similarity.handle.SimilarityHandleMessage;
import io.charlie.web.modular.task.similarity.mq.SimilarlyQueueProperties;
import io.charlie.web.modular.task.similarity.service.SimilarityProgressService;
import io.charlie.web.utils.similarity.utils.CodeTokenUtil;
import io.charlie.web.utils.similarity.utils.TokenDetail;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.MethodOrderer;
import org.junit.jupiter.api.Order;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.TestInstance;
import org.junit.jupiter.api.TestMethodOrder;
import org.springframework.amqp.core.Message;
import org.springframework.amqp.core.MessageProperties;
import org.springframework.amqp.rabbit.core.RabbitTemplate;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.data.redis.core.RedisTemplate;
import org.springframework.jdbc.core.JdbcTemplate;

import java.math.BigDecimal;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Date;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.UUID;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.TimeUnit;

import jakarta.validation.ConstraintViolationException;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

@SpringBootTest(classes = Application.class)
@TestMethodOrder(MethodOrderer.OrderAnnotation.class)
@TestInstance(TestInstance.Lifecycle.PER_CLASS)
class LocalPipelineIT {

    private static final String PROBLEM_ID = "junit_judge_a_plus_b";
    private static final String SIM_PROBLEM_ID = "junit_pipe_sim";
    private static final String SET_ID = "junit_pipe_set";
    private static final String CONTEST_ID = "junit_pipe_contest";
    private static final String JUDGE_USER = "junit_judge";
    private static final String SIM_USER = "junit_sim";
    private static final String PASSWORD_HASH =
            "$2a$10$QD.NTjOqLUNez0Be6Gx.DexkDj9aqdZ2rrB397XsIRqfabJRY4BeO";
    private static final Path SIMILARITY_LOG = Path.of("/tmp/acoj-local/similarity.log");

    @Autowired private DataSubmitController dataSubmitController;
    @Autowired private DataSubmitService dataSubmitService;
    @Autowired private TaskSimilarityController taskSimilarityController;
    @Autowired private SysUserMapper sysUserMapper;
    @Autowired private SysUserRoleMapper sysUserRoleMapper;
    @Autowired private DataJudgeCaseMapper dataJudgeCaseMapper;
    @Autowired private DataSubmitMapper dataSubmitMapper;
    @Autowired private DataLibraryMapper dataLibraryMapper;
    @Autowired private DataProblemMapper dataProblemMapper;
    @Autowired private TaskReportsMapper taskReportsMapper;
    @Autowired private TaskSimilarityMapper taskSimilarityMapper;
    @Autowired private DataSolvedMapper dataSolvedMapper;
    @Autowired private DataProgressMapper dataProgressMapper;
    @Autowired private DataSetMapper dataSetMapper;
    @Autowired private DataSetProblemMapper dataSetProblemMapper;
    @Autowired private DataContestMapper dataContestMapper;
    @Autowired private DataContestProblemMapper dataContestProblemMapper;
    @Autowired private DataContestParticipantMapper dataContestParticipantMapper;
    @Autowired private CodeTokenUtil codeTokenUtil;
    @Autowired private JudgeHandleMessage judgeHandleMessage;
    @Autowired private SimilarityHandleMessage similarityHandleMessage;
    @Autowired private SimilarityProgressService progressService;
    @Autowired private RedisTemplate<String, Object> redisTemplate;
    @Autowired private DataProblemMapper problemMapper;
    @Autowired private RabbitTemplate rabbitTemplate;
    @Autowired private JudgeQueueProperties judgeQueueProperties;
    @Autowired private SimilarlyQueueProperties similarlyQueueProperties;
    @Autowired private JdbcTemplate jdbcTemplate;

    @BeforeAll
    void seedLanguageLibraries() {
        DataProblem problem = dataProblemMapper.selectById(SIM_PROBLEM_ID);
        if (problem == null) {
            problem = new DataProblem();
            problem.setId(SIM_PROBLEM_ID);
            problem.setDisplayId("J-PIPE");
            problem.setCategoryId("0");
            problem.setTitle("Pipeline similarity");
            problem.setMaxTime(new BigDecimal("1000"));
            problem.setMaxMemory(new BigDecimal("65536"));
            problem.setAllowedLanguages(List.of("c", "cpp", "java", "go", "python"));
            problem.setThreshold(new BigDecimal("0.50"));
            problem.setDeleted(false);
            dataProblemMapper.insert(problem);
        }
        seedPair("c", C_OK, C_OK, C_DIFF);
        seedPair("cpp", CPP_OK, CPP_OK, CPP_DIFF);
        seedPair("java", JAVA_OK, JAVA_OK, JAVA_DIFF);
        seedPair("go", GO_OK, GO_OK, GO_DIFF);
        seedPair("python", PY_OK, PY_OK, PY_DIFF);
        seedLargeJavaLibraries(200);
        seedSetAndContest();
        restoreJudgeCaseTable();
    }

    @BeforeEach
    void login() {
        SysUser user = sysUserMapper.selectOne(new LambdaQueryWrapper<SysUser>()
                .eq(SysUser::getUsername, JUDGE_USER));
        assertNotNull(user);
        StpUtil.login(user.getId(), "CLIENT");
    }

    @AfterEach
    void logout() {
        restoreJudgeCaseTable();
        if (StpUtil.isLogin()) {
            StpUtil.logout();
        }
    }

    @AfterAll
    void restoreSimilarityWorker() throws Exception {
        restartSimilarity(null);
    }

    @Test
    @Order(1)
    @DisplayName("compiled and interpreted languages full verdicts")
    void languageVerdictsAndPersistence() throws Exception {
        for (String language : List.of("c", "cpp", "java", "go", "python")) {
            DataSubmit ac = submitAndWait(okCode(language), language);
            assertEquals(JudgeStatus.ACCEPTED.getValue(), ac.getStatus(), language + " AC");
            assertPersistedNormalized(ac.getId());

            DataSubmit wa = submitAndWait(waCode(language), language);
            assertEquals(JudgeStatus.WRONG_ANSWER.getValue(), wa.getStatus(), language + " WA");
            assertPersistedNormalized(wa.getId());

            DataSubmit re = submitAndWait(reCode(language), language);
            assertEquals(JudgeStatus.RUNTIME_ERROR.getValue(), re.getStatus(), language + " RE");

            DataSubmit tle = submitAndWait(tleCode(language), language);
            assertTrue(Set.of(
                    JudgeStatus.TIME_LIMIT_EXCEEDED.getValue(),
                    JudgeStatus.MEMORY_LIMIT_EXCEEDED.getValue()
            ).contains(tle.getStatus()), language + " TLE/MLE actual=" + tle.getStatus());
        }

        for (String language : List.of("c", "cpp", "java", "go")) {
            DataSubmit ce = submitAndWait(ceCode(language), language);
            assertEquals(JudgeStatus.COMPILATION_ERROR.getValue(), ce.getStatus(), language + " CE");
            assertNotNull(ce.getMessage());
            assertFalse(ce.getMessage().isBlank());
        }

        DataSubmit warn = submitAndWait(CPP_WARN, "cpp");
        assertEquals(JudgeStatus.ACCEPTED.getValue(), warn.getStatus());

        DataSubmit pySyntax = submitAndWait(PY_SYNTAX, "python");
        assertEquals(JudgeStatus.RUNTIME_ERROR.getValue(), pySyntax.getStatus());
        assertTrue(pySyntax.getMessage().contains("SyntaxError"));
    }

    @Test
    @Order(2)
    @DisplayName("rejudge same submit keeps one case row per case_sign")
    void rejudgeDoesNotDuplicateCases() throws Exception {
        DataSubmit ac = submitAndWait(CPP_OK, "cpp");
        int before = countCases(ac.getId());
        assertEquals(3, before);

        DataSubmit stored = dataSubmitMapper.selectById(ac.getId());
        DataProblem problem = problemMapper.selectById(PROBLEM_ID);
        JudgeSubmitDto dto = new JudgeSubmitDto();
        dto.setId(stored.getId());
        dto.setUserId(stored.getUserId());
        dto.setProblemId(stored.getProblemId());
        dto.setLanguage(stored.getLanguage());
        dto.setCode(stored.getCode());
        dto.setSubmitType(true);
        dto.setJudgeTaskId(stored.getJudgeTaskId());
        dto.setModuleType(stored.getModuleType());
        dto.setModuleId(stored.getModuleId());
        dto.setMaxTime(problem.getMaxTime());
        dto.setMaxMemory(problem.getMaxMemory());
        judgeHandleMessage.sendJudge(dto);

        Thread.sleep(8000L);
        assertEquals(before, countCases(ac.getId()));
        assertPersistedNormalized(ac.getId());
    }

    @Test
    @Order(3)
    @DisplayName("concurrent mixed-language submissions all finish")
    void concurrentJudgeSubmissions() throws Exception {
        List<String> ids = new ArrayList<>();
        ids.add(submitOnly(C_OK, "c"));
        ids.add(submitOnly(CPP_OK, "cpp"));
        ids.add(submitOnly(JAVA_OK, "java"));
        ids.add(submitOnly(GO_OK, "go"));
        ids.add(submitOnly(PY_OK, "python"));
        ids.add(submitOnly(CPP_WA, "cpp"));
        for (String id : ids) {
            DataSubmit done = waitForFinish(id);
            assertTrue(Boolean.TRUE.equals(done.getIsFinish()), id);
            assertFalse("PENDING".equals(done.getStatus()) || "JUDGING".equals(done.getStatus()));
        }
    }

    @Test
    @Order(4)
    @DisplayName("Java Go cpp python c similarity pipelines")
    void similarityAllLanguages() throws Exception {
        loginSim();
        for (String language : List.of("java", "go", "cpp", "python", "c")) {
            BigDecimal high = runPair(language, libId(language, "same_a"), libId(language, "same_b"));
            assertTrue(high.compareTo(new BigDecimal("0.90")) >= 0,
                    language + " identical should be high, actual=" + high);
            BigDecimal low = runPair(language, libId(language, "same_a"), libId(language, "diff"));
            assertTrue(low.compareTo(new BigDecimal("0.70")) < 0,
                    language + " different should be low, actual=" + low);
        }
    }

    @Test
    @Order(5)
    @DisplayName("similarity redelivery keeps pair count and COMPLETED")
    void similarityRedeliveryIsIdempotent() throws Exception {
        loginSim();
        ReportWait first = runPairWait("java", libId("java", "same_a"), libId("java", "same_b"));
        long before = pairCount(first.taskId);
        assertEquals(1, before);

        SimilaritySubmitDto dto = new SimilaritySubmitDto();
        dto.setReportId(first.reportId);
        dto.setTaskId(first.taskId);
        dto.setLibIds(List.of(libId("java", "same_a"), libId("java", "same_b")));
        dto.setMinMatchLength(8);
        dto.setThreshold(new BigDecimal("0.50"));
        dto.setTaskType(true);
        similarityHandleMessage.sendSimilarity(dto);
        Thread.sleep(8000L);

        assertEquals(before, pairCount(first.taskId));
        TaskReports report = taskReportsMapper.selectById(first.reportId);
        assertEquals(SimilarityExecStatus.COMPLETED.getValue(), report.getExecStatus());
    }

    @Test
    @Order(6)
    @DisplayName("progress falls back to completed report after Redis key deletion")
    void progressFallsBackWhenRedisMissing() throws Exception {
        loginSim();
        ReportWait done = runPairWait("go", libId("go", "same_a"), libId("go", "same_b"));
        redisTemplate.delete("similarity:progress:" + done.taskId);
        SimilarityProgressDto progress = progressService.getProgress(done.taskId);
        assertNotNull(progress);
        assertEquals("completed", progress.getStatus());
    }

    @Test
    @Order(7)
    @DisplayName("concurrent similarity tasks all complete")
    void concurrentSimilarityTasks() throws Exception {
        loginSim();
        List<ReportWait> tasks = new ArrayList<>();
        tasks.add(startPair("java", libId("java", "same_a"), libId("java", "same_b")));
        tasks.add(startPair("go", libId("go", "same_a"), libId("go", "diff")));
        tasks.add(startPair("python", libId("python", "same_a"), libId("python", "same_b")));
        for (ReportWait task : tasks) {
            waitReportTerminal(task, 90);
            TaskReports report = taskReportsMapper.selectById(task.reportId);
            assertEquals(SimilarityExecStatus.COMPLETED.getValue(), report.getExecStatus(), task.taskId);
            assertEquals(1, pairCount(task.taskId));
        }
    }

    @Test
    @Order(8)
    @DisplayName("near-limit 200 Java libraries complete pairwise without FAILED")
    void largeJavaPairwise() throws Exception {
        loginSim();
        BatchLibraryQueryParam param = new BatchLibraryQueryParam();
        param.setModuleType("PROBLEM");
        param.setModuleId("junit_big_sim");
        param.setProblemId("junit_big_sim");
        param.setLanguage("java");
        param.setCompareMode("MULTI_BY_MULTI");
        param.setMinMatchLength(8);

        Result<?> batchResult = taskSimilarityController.batch(param);
        assertTrue(Boolean.TRUE.equals(batchResult.getSuccess()), String.valueOf(batchResult.getMessage()));
        String reportId = (String) batchResult.getData();
        TaskReports report = taskReportsMapper.selectById(reportId);
        ReportWait wait = new ReportWait(reportId, report.getTaskId());
        waitReportTerminal(wait, 600);

        TaskReports done = taskReportsMapper.selectById(reportId);
        assertEquals(SimilarityExecStatus.COMPLETED.getValue(), done.getExecStatus(),
                "large task should complete, status=" + done.getExecStatus() + " msg=" + done.getExecMessage());
        long pairs = pairCount(done.getTaskId());
        assertEquals(200 * 199 / 2, pairs);
        assertNotNull(done.getMaxSimilarity());
    }

    @Test
    @Order(9)
    @DisplayName("empty whitespace unsupported language and malformed MQ messages")
    void submitAndMessageBoundaries() throws Exception {
        ConstraintViolationException emptyRejected = assertThrows(
                ConstraintViolationException.class, () -> submitOnly("", "python"));
        assertTrue(emptyRejected.getMessage().contains("代码不能为空"), emptyRejected.getMessage());

        DataSubmit empty = waitForFinish(submitViaService("", "python"));
        assertTrue(Boolean.TRUE.equals(empty.getIsFinish()));
        assertFalse(Set.of("PENDING", "JUDGING").contains(empty.getStatus()), "empty actual=" + empty.getStatus());

        DataSubmit blank = submitAndWait("   \n\t  ", "python");
        assertTrue(Boolean.TRUE.equals(blank.getIsFinish()));
        assertFalse(Set.of("PENDING", "JUDGING").contains(blank.getStatus()), "blank actual=" + blank.getStatus());

        DataSubmit unsupported = submitAndWait(PY_OK, "rust");
        assertEquals(JudgeStatus.SYSTEM_ERROR.getValue(), unsupported.getStatus());
        assertNotNull(unsupported.getMessage());
        assertTrue(unsupported.getMessage().contains("不支持的语言"), unsupported.getMessage());

        publishRaw(judgeQueueProperties.getCommon().getExchange(),
                judgeQueueProperties.getCommon().getRoutingKey(), "{not-json");
        publishRaw(similarlyQueueProperties.getCommon().getExchange(),
                similarlyQueueProperties.getCommon().getRoutingKey(), "{not-json");
        Thread.sleep(1500L);

        DataSubmit afterBadJson = submitAndWait(PY_OK, "python");
        assertEquals(JudgeStatus.ACCEPTED.getValue(), afterBadJson.getStatus());
        loginSim();
        ReportWait afterBadSim = runPairWait("java", libId("java", "same_a"), libId("java", "same_b"));
        TaskReports report = taskReportsMapper.selectById(afterBadSim.reportId);
        assertEquals(SimilarityExecStatus.COMPLETED.getValue(), report.getExecStatus());
    }

    @Test
    @Order(10)
    @DisplayName("explicit MLE OLE and checker whitespace accepted")
    void resourceLimitsAndCheckerWhitespace() throws Exception {
        DataSubmit mle = submitAndWait(PY_MLE, "python");
        assertEquals(JudgeStatus.MEMORY_LIMIT_EXCEEDED.getValue(), mle.getStatus(), "MLE actual=" + mle.getStatus());

        DataSubmit ole = submitAndWait(PY_OLE, "python");
        assertEquals(JudgeStatus.OUTPUT_LIMIT_EXCEEDED.getValue(), ole.getStatus(), "OLE actual=" + ole.getStatus());

        DataSubmit checker = submitAndWait(CPP_CHECKER_WS, "cpp");
        assertEquals(JudgeStatus.ACCEPTED.getValue(), checker.getStatus(),
                "checker whitespace should AC, actual=" + checker.getStatus());
        assertPersistedNormalized(checker.getId());
    }

    @Test
    @Order(11)
    @DisplayName("persist failure marks SYSTEM_ERROR and later submits recover")
    void persistFailureMarksSystemError() throws Exception {
        hideJudgeCaseTable();
        try {
            DataSubmit failed = submitAndWait(CPP_OK, "cpp");
            assertEquals(JudgeStatus.SYSTEM_ERROR.getValue(), failed.getStatus(),
                    "persist fail actual=" + failed.getStatus() + " msg=" + failed.getMessage());
            assertNotNull(failed.getMessage());
            assertTrue(failed.getMessage().contains("落库失败"), failed.getMessage());
        } finally {
            restoreJudgeCaseTable();
        }

        DataSubmit recovered = submitAndWait(CPP_OK, "cpp");
        assertEquals(JudgeStatus.ACCEPTED.getValue(), recovered.getStatus());
        assertPersistedNormalized(recovered.getId());
    }

    @Test
    @Order(12)
    @DisplayName("SET and CONTEST judge closed loop writes solved library and set progress")
    void setAndContestClosedLoop() throws Exception {
        resetSetContestSideEffects();
        DataSubmit setWa = submitModuleAndWait("SET", SET_ID, CPP_WA, "cpp");
        assertEquals(JudgeStatus.WRONG_ANSWER.getValue(), setWa.getStatus());
        assertEquals("SET", setWa.getModuleType());
        assertEquals(SET_ID, setWa.getModuleId());
        DataSolved setWaSolved = waitSolved(SET_ID, "SET", PROBLEM_ID);
        assertFalse(Boolean.TRUE.equals(setWaSolved.getSolved()));
        DataProgress attempted = waitProgress(SET_ID, PROBLEM_ID);
        assertEquals("ATTEMPTED", attempted.getStatus());
        assertFalse(Boolean.TRUE.equals(attempted.getCompleted()));

        DataSubmit setAc = submitModuleAndWait("SET", SET_ID, CPP_OK, "cpp");
        assertEquals(JudgeStatus.ACCEPTED.getValue(), setAc.getStatus());
        DataSolved setSolved = waitSolved(SET_ID, "SET", PROBLEM_ID);
        assertTrue(Boolean.TRUE.equals(setSolved.getSolved()));
        waitLibrary("SET", SET_ID, PROBLEM_ID, "cpp");
        DataProgress completed = waitProgress(SET_ID, PROBLEM_ID);
        assertEquals("ACCEPTED", completed.getStatus());
        assertTrue(Boolean.TRUE.equals(completed.getCompleted()));

        DataSubmit contestAc = submitModuleAndWait("CONTEST", CONTEST_ID, PY_OK, "python");
        assertEquals(JudgeStatus.ACCEPTED.getValue(), contestAc.getStatus());
        assertEquals("CONTEST", contestAc.getModuleType());
        assertEquals(CONTEST_ID, contestAc.getModuleId());
        DataSolved contestSolved = waitSolved(CONTEST_ID, "CONTEST", PROBLEM_ID);
        assertTrue(Boolean.TRUE.equals(contestSolved.getSolved()));
        waitLibrary("CONTEST", CONTEST_ID, PROBLEM_ID, "python");
    }

    @Test
    @Order(13)
    @DisplayName("similarity deadline requeues without FAILED then completes")
    void similarityDeadlineRequeuesThenCompletes() throws Exception {
        loginSim();
        restartSimilarity(800L);
        try {
            BatchLibraryQueryParam param = new BatchLibraryQueryParam();
            param.setModuleType("PROBLEM");
            param.setModuleId("junit_big_sim");
            param.setProblemId("junit_big_sim");
            param.setLanguage("java");
            param.setCompareMode("MULTI_BY_MULTI");
            param.setMinMatchLength(8);
            Result<?> batchResult = taskSimilarityController.batch(param);
            assertTrue(Boolean.TRUE.equals(batchResult.getSuccess()), String.valueOf(batchResult.getMessage()));
            String reportId = (String) batchResult.getData();
            TaskReports report = taskReportsMapper.selectById(reportId);
            String taskId = report.getTaskId();

            long logOffset = Files.exists(SIMILARITY_LOG) ? Files.size(SIMILARITY_LOG) : 0L;
            boolean sawTimeout = false;
            for (int i = 0; i < 20; i++) {
                TaskReports current = taskReportsMapper.selectById(reportId);
                assertFalse(SimilarityExecStatus.FAILED.getValue().equals(current.getExecStatus()),
                        "deadline must not mark FAILED: " + current.getExecMessage());
                String appended = similarityLogSince(logOffset);
                if (appended.contains("查重任务超时") && appended.contains(taskId)) {
                    sawTimeout = true;
                    break;
                }
                Thread.sleep(1000L);
            }
            assertTrue(sawTimeout, "expected similarity deadline log for task " + taskId);
            TaskReports during = taskReportsMapper.selectById(reportId);
            assertFalse(SimilarityExecStatus.FAILED.getValue().equals(during.getExecStatus()));
            assertFalse(SimilarityExecStatus.COMPLETED.getValue().equals(during.getExecStatus()),
                    "short timeout should not finish 200-lib pairwise");

            restartSimilarity(null);
            ReportWait wait = new ReportWait(reportId, taskId);
            waitReportTerminal(wait, 600);
            TaskReports done = taskReportsMapper.selectById(reportId);
            assertEquals(SimilarityExecStatus.COMPLETED.getValue(), done.getExecStatus(),
                    "redelivered large task should complete, status=" + done.getExecStatus()
                            + " msg=" + done.getExecMessage());
            assertEquals(200 * 199 / 2, pairCount(taskId));
        } finally {
            restartSimilarity(null);
        }
    }

    private void loginSim() {
        if (StpUtil.isLogin()) {
            StpUtil.logout();
        }
        SysUser user = sysUserMapper.selectOne(new LambdaQueryWrapper<SysUser>()
                .eq(SysUser::getUsername, SIM_USER));
        assertNotNull(user, "junit_sim missing");
        StpUtil.login(user.getId(), "CLIENT");
    }

    private void seedPair(String language, String sameA, String sameB, String diff) {
        upsertLibrary(libId(language, "same_a"), "junit_pipe_" + language + "_a", language, sameA, SIM_PROBLEM_ID);
        upsertLibrary(libId(language, "same_b"), "junit_pipe_" + language + "_b", language, sameB, SIM_PROBLEM_ID);
        upsertLibrary(libId(language, "diff"), "junit_pipe_" + language + "_d", language, diff, SIM_PROBLEM_ID);
    }

    private void seedLargeJavaLibraries(int count) {
        DataProblem problem = dataProblemMapper.selectById("junit_big_sim");
        if (problem == null) {
            problem = new DataProblem();
            problem.setId("junit_big_sim");
            problem.setDisplayId("J-BIG");
            problem.setCategoryId("0");
            problem.setTitle("Large similarity");
            problem.setMaxTime(new BigDecimal("1000"));
            problem.setMaxMemory(new BigDecimal("65536"));
            problem.setAllowedLanguages(List.of("java"));
            problem.setThreshold(new BigDecimal("0.50"));
            problem.setDeleted(false);
            dataProblemMapper.insert(problem);
        }
        for (int i = 0; i < count; i++) {
            String userId = String.format("junit_big_u_%03d", i);
            String libId = String.format("junit_big_lib_%03d", i);
            String code = JAVA_OK + "\n// sample " + i + "\n";
            upsertLibrary(libId, userId, "java", code, "junit_big_sim");
        }
    }

    private void seedSetAndContest() {
        SysUser judge = sysUserMapper.selectOne(new LambdaQueryWrapper<SysUser>()
                .eq(SysUser::getUsername, JUDGE_USER));
        assertNotNull(judge, "junit_judge missing");
        Date now = new Date();
        if (dataSetMapper.selectById(SET_ID) == null) {
            DataSet dataSet = new DataSet();
            dataSet.setId(SET_ID);
            dataSet.setSetType(1);
            dataSet.setTitle("Pipeline set");
            dataSet.setCategoryId("0");
            dataSet.setDifficulty(1);
            dataSet.setIsVisible(true);
            dataSet.setUseAi(false);
            dataSet.setDeleted(false);
            dataSetMapper.insert(dataSet);
        }
        if (dataSetProblemMapper.selectById("junit_pipe_set_p") == null) {
            DataSetProblem rel = new DataSetProblem();
            rel.setId("junit_pipe_set_p");
            rel.setSetId(SET_ID);
            rel.setProblemId(PROBLEM_ID);
            rel.setSort(1);
            dataSetProblemMapper.insert(rel);
        }
        DataContest contest = dataContestMapper.selectById(CONTEST_ID);
        if (contest == null) {
            contest = new DataContest();
            contest.setId(CONTEST_ID);
            contest.setTitle("Pipeline contest");
            contest.setContestType("OI");
            contest.setRuleType("OI");
            contest.setMaxTeamMembers(1);
            contest.setIsTeamContest(false);
            contest.setIsVisible(true);
            contest.setIsPublic(true);
            contest.setDeleted(false);
            contest.setContestStartTime(new Date(now.getTime() - 3_600_000L));
            contest.setContestEndTime(new Date(now.getTime() + 86_400_000L));
            contest.setAllowedLanguages(List.of("c", "cpp", "java", "go", "python"));
            contest.setStatus("RUNNING");
            dataContestMapper.insert(contest);
        } else {
            contest.setContestStartTime(new Date(now.getTime() - 3_600_000L));
            contest.setContestEndTime(new Date(now.getTime() + 86_400_000L));
            contest.setAllowedLanguages(List.of("c", "cpp", "java", "go", "python"));
            contest.setStatus("RUNNING");
            dataContestMapper.updateById(contest);
        }
        if (dataContestProblemMapper.selectById("junit_pipe_ct_p") == null) {
            DataContestProblem problem = new DataContestProblem();
            problem.setId("junit_pipe_ct_p");
            problem.setContestId(CONTEST_ID);
            problem.setProblemId(PROBLEM_ID);
            problem.setProblemCode("A");
            problem.setDisplayId("J-AB");
            problem.setScore(100);
            problem.setSort(1);
            problem.setSubmitCount(0);
            problem.setAcceptCount(0);
            problem.setDeleted(false);
            dataContestProblemMapper.insert(problem);
        }
        DataContestParticipant participant = dataContestParticipantMapper.selectById("junit_pipe_ct_u");
        if (participant == null) {
            participant = new DataContestParticipant();
            participant.setId("junit_pipe_ct_u");
            participant.setContestId(CONTEST_ID);
            participant.setUserId(judge.getId());
            participant.setRegisterTime(now);
            participant.setStatus("REGISTERED");
            participant.setDeleted(false);
            dataContestParticipantMapper.insert(participant);
        }
    }

    private void upsertLibrary(String libId, String userId, String language, String code, String problemId) {
        ensureUser(userId);
        TokenDetail tokens = codeTokenUtil.getCodeTokensDetail(language, code);
        DataLibrary existing = dataLibraryMapper.selectById(libId);
        DataLibrary library = existing == null ? new DataLibrary() : existing;
        library.setId(libId);
        library.setUserId(userId);
        library.setModuleType("PROBLEM");
        library.setModuleId(problemId);
        library.setProblemId(problemId);
        library.setLanguage(language);
        library.setCode(code);
        library.setCodeLength(code.length());
        library.setCodeToken(tokens.getTokens());
        library.setCodeTokenName(tokens.getTokenNames());
        library.setCodeTokenTexts(tokens.getTokenTexts());
        library.setSubmitTime(new Date());
        library.setDeleted(false);
        if (existing == null) {
            dataLibraryMapper.insert(library);
        } else {
            dataLibraryMapper.updateById(library);
        }
    }

    private void ensureUser(String userId) {
        if (sysUserMapper.selectById(userId) != null) {
            return;
        }
        SysUser user = new SysUser();
        user.setId(userId);
        user.setGroupId("1");
        user.setUsername(userId);
        user.setPassword(PASSWORD_HASH);
        user.setNickname(userId);
        user.setDeleted(false);
        sysUserMapper.insert(user);
        SysUserRole role = new SysUserRole();
        role.setId(userId + "_role");
        role.setUserId(userId);
        role.setRoleId("3");
        sysUserRoleMapper.insert(role);
    }

    private BigDecimal runPair(String language, String libA, String libB) throws Exception {
        ReportWait wait = runPairWait(language, libA, libB);
        List<TaskSimilarity> rows = taskSimilarityMapper.selectList(
                new LambdaQueryWrapper<TaskSimilarity>().eq(TaskSimilarity::getTaskId, wait.taskId));
        assertEquals(1, rows.size());
        return rows.getFirst().getSimilarity();
    }

    private ReportWait runPairWait(String language, String libA, String libB) throws Exception {
        ReportWait wait = startPair(language, libA, libB);
        waitReportTerminal(wait, 90);
        return wait;
    }

    private ReportWait startPair(String language, String libA, String libB) {
        DataLibrary a = dataLibraryMapper.selectById(libA);
        DataLibrary b = dataLibraryMapper.selectById(libB);
        BatchLibraryQueryParam param = new BatchLibraryQueryParam();
        param.setModuleType("PROBLEM");
        param.setModuleId(SIM_PROBLEM_ID);
        param.setProblemId(SIM_PROBLEM_ID);
        param.setLanguage(language);
        param.setCompareMode("MULTI_BY_MULTI");
        param.setUserIds(List.of(a.getUserId(), b.getUserId()));
        param.setMinMatchLength(8);
        Result<?> batchResult = taskSimilarityController.batch(param);
        assertTrue(Boolean.TRUE.equals(batchResult.getSuccess()), String.valueOf(batchResult.getMessage()));
        String reportId = (String) batchResult.getData();
        TaskReports report = taskReportsMapper.selectById(reportId);
        return new ReportWait(reportId, report.getTaskId());
    }

    private void waitReportTerminal(ReportWait wait, int retries) throws InterruptedException {
        for (int i = 0; i < retries; i++) {
            TaskReports report = taskReportsMapper.selectById(wait.reportId);
            if (report != null && (SimilarityExecStatus.COMPLETED.getValue().equals(report.getExecStatus())
                    || SimilarityExecStatus.FAILED.getValue().equals(report.getExecStatus()))) {
                return;
            }
            Thread.sleep(2000L);
        }
        throw new AssertionError("similarity timed out report=" + wait.reportId);
    }

    private long pairCount(String taskId) {
        return taskSimilarityMapper.selectCount(
                new LambdaQueryWrapper<TaskSimilarity>().eq(TaskSimilarity::getTaskId, taskId));
    }

    private DataSubmit submitAndWait(String code, String language) throws InterruptedException {
        return waitForFinish(submitOnly(code, language));
    }

    private DataSubmit submitModuleAndWait(String moduleType, String moduleId, String code, String language)
            throws InterruptedException {
        DataSubmitExeParam param = new DataSubmitExeParam();
        param.setJudgeTaskId("task-pipe-" + UUID.randomUUID());
        param.setProblemId(PROBLEM_ID);
        param.setModuleType(moduleType);
        param.setModuleId(moduleId);
        param.setLanguage(language);
        param.setCode(code);
        param.setSubmitType(true);
        Result<?> submitResult = "SET".equals(moduleType)
                ? dataSubmitController.setExecute(param)
                : dataSubmitController.contestExecute(param);
        assertTrue(Boolean.TRUE.equals(submitResult.getSuccess()), String.valueOf(submitResult.getMessage()));
        return waitForFinish((String) submitResult.getData());
    }

    private String submitViaService(String code, String language) {
        DataSubmitExeParam param = new DataSubmitExeParam();
        param.setJudgeTaskId("task-pipe-" + UUID.randomUUID());
        param.setProblemId(PROBLEM_ID);
        param.setLanguage(language);
        param.setCode(code);
        param.setSubmitType(true);
        return dataSubmitService.handleProblemSubmit(param);
    }

    private String submitOnly(String code, String language) {
        DataSubmitExeParam param = new DataSubmitExeParam();
        param.setJudgeTaskId("task-pipe-" + UUID.randomUUID());
        param.setProblemId(PROBLEM_ID);
        param.setLanguage(language);
        param.setCode(code);
        param.setSubmitType(true);
        Result<?> submitResult = dataSubmitController.execute(param);
        assertTrue(Boolean.TRUE.equals(submitResult.getSuccess()), String.valueOf(submitResult.getMessage()));
        return (String) submitResult.getData();
    }

    private DataSubmit waitForFinish(String submitId) throws InterruptedException {
        DataSubmitIdParam idParam = new DataSubmitIdParam();
        idParam.setId(submitId);
        for (int i = 0; i < 90; i++) {
            Result<?> detailResult = dataSubmitController.detailClient(idParam);
            DataSubmit data = (DataSubmit) detailResult.getData();
            if (Boolean.TRUE.equals(data.getIsFinish())) {
                return data;
            }
            Thread.sleep(2000L);
        }
        throw new AssertionError("Judging timed out, submitId=" + submitId);
    }

    private void assertPersistedNormalized(String submitId) {
        List<DataJudgeCase> cases = dataJudgeCaseMapper.selectList(
                new LambdaQueryWrapper<DataJudgeCase>().eq(DataJudgeCase::getSubmitId, submitId));
        assertEquals(3, cases.size(), "expected 3 formal cases for " + submitId);
        Map<String, Integer> signs = new ConcurrentHashMap<>();
        for (DataJudgeCase judgeCase : cases) {
            assertFalse("RUN_SUCCESS".equals(judgeCase.getStatus()), "normalized status required");
            signs.merge(judgeCase.getCaseSign(), 1, Integer::sum);
        }
        signs.values().forEach(count -> assertEquals(1, count));
    }

    private int countCases(String submitId) {
        return Math.toIntExact(dataJudgeCaseMapper.selectCount(
                new LambdaQueryWrapper<DataJudgeCase>().eq(DataJudgeCase::getSubmitId, submitId)));
    }

    private DataSolved waitSolved(String moduleId, String moduleType, String problemId) throws InterruptedException {
        SysUser user = sysUserMapper.selectOne(new LambdaQueryWrapper<SysUser>()
                .eq(SysUser::getUsername, JUDGE_USER));
        for (int i = 0; i < 30; i++) {
            DataSolved solved = dataSolvedMapper.selectOne(new LambdaQueryWrapper<DataSolved>()
                    .eq(DataSolved::getUserId, user.getId())
                    .eq(DataSolved::getModuleType, moduleType)
                    .eq(DataSolved::getModuleId, moduleId)
                    .eq(DataSolved::getProblemId, problemId)
                    .last("LIMIT 1"));
            if (solved != null) {
                return solved;
            }
            Thread.sleep(1000L);
        }
        throw new AssertionError("solved missing module=" + moduleType + " id=" + moduleId);
    }

    private void waitLibrary(String moduleType, String moduleId, String problemId, String language)
            throws InterruptedException {
        SysUser user = sysUserMapper.selectOne(new LambdaQueryWrapper<SysUser>()
                .eq(SysUser::getUsername, JUDGE_USER));
        for (int i = 0; i < 30; i++) {
            DataLibrary library = dataLibraryMapper.selectOne(new LambdaQueryWrapper<DataLibrary>()
                    .eq(DataLibrary::getUserId, user.getId())
                    .eq(DataLibrary::getModuleType, moduleType)
                    .eq(DataLibrary::getModuleId, moduleId)
                    .eq(DataLibrary::getProblemId, problemId)
                    .eq(DataLibrary::getLanguage, language)
                    .last("LIMIT 1"));
            if (library != null) {
                return;
            }
            Thread.sleep(1000L);
        }
        throw new AssertionError("library missing module=" + moduleType + " id=" + moduleId);
    }

    private DataProgress waitProgress(String setId, String problemId) throws InterruptedException {
        SysUser user = sysUserMapper.selectOne(new LambdaQueryWrapper<SysUser>()
                .eq(SysUser::getUsername, JUDGE_USER));
        for (int i = 0; i < 30; i++) {
            DataProgress progress = dataProgressMapper.selectOne(new LambdaQueryWrapper<DataProgress>()
                    .eq(DataProgress::getUserId, user.getId())
                    .eq(DataProgress::getModuleType, "SET")
                    .eq(DataProgress::getModuleId, setId)
                    .eq(DataProgress::getProblemId, problemId)
                    .last("LIMIT 1"));
            if (progress != null) {
                return progress;
            }
            Thread.sleep(1000L);
        }
        throw new AssertionError("set progress missing set=" + setId);
    }

    private void publishRaw(String exchange, String routingKey, String body) {
        MessageProperties properties = new MessageProperties();
        properties.setContentType(MessageProperties.CONTENT_TYPE_JSON);
        rabbitTemplate.send(exchange, routingKey, new Message(body.getBytes(StandardCharsets.UTF_8), properties));
    }

    private void hideJudgeCaseTable() {
        restoreJudgeCaseTable();
        jdbcTemplate.execute("RENAME TABLE data_judge_case TO data_judge_case_hold");
    }

    private void restoreJudgeCaseTable() {
        Integer hold = jdbcTemplate.queryForObject(
                "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'data_judge_case_hold'",
                Integer.class);
        Integer live = jdbcTemplate.queryForObject(
                "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'data_judge_case'",
                Integer.class);
        if (hold != null && hold > 0 && (live == null || live == 0)) {
            jdbcTemplate.execute("RENAME TABLE data_judge_case_hold TO data_judge_case");
        } else if (hold != null && hold > 0 && live != null && live > 0) {
            jdbcTemplate.execute("DROP TABLE data_judge_case_hold");
        }
    }

    private void restartSimilarity(Long timeoutMs) throws Exception {
        new ProcessBuilder("bash", "-lc", "pkill -f 'similar-local.yaml' || true")
                .start().waitFor(10, TimeUnit.SECONDS);
        for (int i = 0; i < 20; i++) {
            Process check = new ProcessBuilder("bash", "-lc", "pgrep -f 'similar-local.yaml' >/dev/null")
                    .start();
            if (check.waitFor(5, TimeUnit.SECONDS) && check.exitValue() != 0) {
                break;
            }
            Thread.sleep(250L);
        }
        long before = Files.exists(SIMILARITY_LOG) ? Files.size(SIMILARITY_LOG) : 0L;
        Path simDir = Path.of(System.getProperty("user.dir")).toAbsolutePath();
        if (simDir.getFileName() != null && "service-system".equals(simDir.getFileName().toString())) {
            simDir = simDir.getParent().resolve("service-similarity");
        } else {
            simDir = simDir.resolve("service-similarity");
        }
        String timeoutPrefix = timeoutMs == null ? "" : "ACOJ_SIMILARITY_TIMEOUT_MS=" + timeoutMs + " ";
        ProcessBuilder start = new ProcessBuilder(
                "bash", "-c",
                "export PATH=/home/jiang/workspace/sdks/go127/bin:$PATH; "
                        + timeoutPrefix
                        + "nohup go run main.go -f /tmp/acoj-local/similar-local.yaml -nacos >> /tmp/acoj-local/similarity.log 2>&1 &");
        start.directory(simDir.toFile());
        start.start().waitFor(10, TimeUnit.SECONDS);
        for (int i = 0; i < 60; i++) {
            if (Files.exists(SIMILARITY_LOG) && Files.size(SIMILARITY_LOG) > before) {
                if (similarityLogSince(before).contains("相似消费者已成功启动")) {
                    return;
                }
            }
            Thread.sleep(1000L);
        }
        throw new AssertionError("similarity worker did not become ready");
    }

    private String similarityLogSince(long offset) throws Exception {
        if (!Files.exists(SIMILARITY_LOG)) {
            return "";
        }
        byte[] all = Files.readAllBytes(SIMILARITY_LOG);
        int start = (int) Math.min(offset, all.length);
        return new String(all, start, all.length - start, StandardCharsets.UTF_8);
    }

    private void resetSetContestSideEffects() {
        SysUser user = sysUserMapper.selectOne(new LambdaQueryWrapper<SysUser>()
                .eq(SysUser::getUsername, JUDGE_USER));
        jdbcTemplate.update(
                "DELETE FROM data_solved WHERE user_id=? AND module_type IN ('SET','CONTEST') AND module_id IN (?,?)",
                user.getId(), SET_ID, CONTEST_ID);
        jdbcTemplate.update(
                "DELETE FROM data_library WHERE user_id=? AND module_type IN ('SET','CONTEST') AND module_id IN (?,?)",
                user.getId(), SET_ID, CONTEST_ID);
        jdbcTemplate.update(
                "DELETE FROM data_progress WHERE user_id=? AND module_type='SET' AND module_id=?",
                user.getId(), SET_ID);
    }

    private static String libId(String language, String kind) {
        return "junit_pipe_" + language + "_" + kind;
    }

    private static String okCode(String language) {
        return switch (language) {
            case "c" -> C_OK;
            case "cpp" -> CPP_OK;
            case "java" -> JAVA_OK;
            case "go" -> GO_OK;
            default -> PY_OK;
        };
    }

    private static String waCode(String language) {
        return switch (language) {
            case "c" -> C_WA;
            case "cpp" -> CPP_WA;
            case "java" -> JAVA_WA;
            case "go" -> GO_WA;
            default -> PY_WA;
        };
    }

    private static String reCode(String language) {
        return switch (language) {
            case "c" -> C_RE;
            case "cpp" -> CPP_RE;
            case "java" -> JAVA_RE;
            case "go" -> GO_RE;
            default -> PY_RE;
        };
    }

    private static String tleCode(String language) {
        return switch (language) {
            case "c" -> C_TLE;
            case "cpp" -> CPP_TLE;
            case "java" -> JAVA_TLE;
            case "go" -> GO_TLE;
            default -> PY_TLE;
        };
    }

    private static String ceCode(String language) {
        return switch (language) {
            case "c" -> C_CE;
            case "cpp" -> CPP_CE;
            case "java" -> JAVA_CE;
            default -> GO_CE;
        };
    }

    private record ReportWait(String reportId, String taskId) {}

    private static final String C_OK = """
            #include <stdio.h>
            int main() {
                long long a, b;
                scanf("%lld %lld", &a, &b);
                printf("%lld\\n", a + b);
                return 0;
            }
            """;
    private static final String C_WA = """
            #include <stdio.h>
            int main() {
                printf("1\\n");
                return 0;
            }
            """;
    private static final String C_RE = """
            int main() {
                int *p = 0;
                return *p;
            }
            """;
    private static final String C_TLE = """
            int main() {
                while (1) {}
                return 0;
            }
            """;
    private static final String C_CE = """
            int main() {
                int a b;
                return 0;
            }
            """;
    private static final String C_DIFF = """
            #include <stdio.h>
            int main() {
                puts("hello-from-c");
                return 0;
            }
            """;

    private static final String CPP_OK = """
            #include <iostream>
            int main() {
                long long a, b;
                std::cin >> a >> b;
                std::cout << a + b << std::endl;
                return 0;
            }
            """;
    private static final String CPP_WA = """
            #include <iostream>
            int main() {
                std::cout << 1 << std::endl;
                return 0;
            }
            """;
    private static final String CPP_RE = """
            #include <vector>
            int main() {
                std::vector<int> v;
                return v.at(100);
            }
            """;
    private static final String CPP_TLE = """
            int main() {
                while (true) {}
                return 0;
            }
            """;
    private static final String CPP_CE = """
            int main() {
                int a b;
                return 0;
            }
            """;
    private static final String CPP_WARN = """
            #include <iostream>
            int main() {
            #warning intentional warning
                long long a, b;
                std::cin >> a >> b;
                std::cout << a + b << std::endl;
                return 0;
            }
            """;
    private static final String CPP_DIFF = """
            #include <string>
            std::string greet(const std::string& name) { return "hi-" + name; }
            int main() { return greet("acoj").size() > 0 ? 0 : 1; }
            """;

    private static final String JAVA_OK = """
            import java.util.Scanner;
            public class Main {
                public static void main(String[] args) {
                    Scanner sc = new Scanner(System.in);
                    System.out.println(sc.nextLong() + sc.nextLong());
                }
            }
            """;
    private static final String JAVA_WA = """
            public class Main {
                public static void main(String[] args) {
                    System.out.println(1);
                }
            }
            """;
    private static final String JAVA_RE = """
            public class Main {
                public static void main(String[] args) {
                    throw new RuntimeException("boom");
                }
            }
            """;
    private static final String JAVA_TLE = """
            public class Main {
                public static void main(String[] args) {
                    while (true) {}
                }
            }
            """;
    private static final String JAVA_CE = """
            public class Main {
                public static void main(String[] args) {
                    int a b;
                }
            }
            """;
    private static final String JAVA_DIFF = """
            public class Main {
                public static void main(String[] args) {
                    java.util.List<String> names = java.util.List.of("alpha", "beta", "gamma");
                    String joined = String.join("-", names);
                    System.out.println(joined.toUpperCase());
                }
            }
            """;

    private static final String GO_OK = """
            package main
            import "fmt"
            func main() {
                var a, b int64
                fmt.Scan(&a, &b)
                fmt.Println(a + b)
            }
            """;
    private static final String GO_WA = """
            package main
            import "fmt"
            func main() { fmt.Println(1) }
            """;
    private static final String GO_RE = """
            package main
            func main() {
                var p *int
                *p = 1
            }
            """;
    private static final String GO_TLE = """
            package main
            func main() {
                for {}
            }
            """;
    private static final String GO_CE = """
            package main
            func main( {
            }
            """;
    private static final String GO_DIFF = """
            package main
            import "fmt"
            func main() { fmt.Println("go different program") }
            """;

    private static final String PY_OK = """
            a, b = map(int, input().split())
            print(a + b)
            """;
    private static final String PY_WA = """
            print(1)
            """;
    private static final String PY_RE = """
            raise RuntimeError("boom")
            """;
    private static final String PY_TLE = """
            while True:
                pass
            """;
    private static final String PY_SYNTAX = """
            def broken(
                pass
            """;
    private static final String PY_DIFF = """
            print("python different program")
            """;
    private static final String PY_MLE = """
            blob = bytearray(80 * 1024 * 1024)
            print(len(blob))
            """;
    private static final String PY_OLE = """
            input()
            print('x' * 3000000)
            """;
    private static final String CPP_CHECKER_WS = """
            #include <stdio.h>
            int main() {
                long long a, b;
                scanf("%lld %lld", &a, &b);
                printf("  %lld  \\n\\n", a + b);
                return 0;
            }
            """;
}
