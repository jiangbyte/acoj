package io.charlie.web.modular.llm.submit;

import cn.hutool.core.util.StrUtil;
import cn.hutool.json.JSONUtil;
import com.baomidou.dynamic.datasource.annotation.DS;
import com.baomidou.mybatisplus.core.conditions.query.LambdaQueryWrapper;
import io.charlie.web.modular.data.judgecase.entity.DataJudgeCase;
import io.charlie.web.modular.data.judgecase.mapper.DataJudgeCaseMapper;
import io.charlie.web.modular.data.submit.entity.DataSubmit;
import io.charlie.web.modular.data.submit.mapper.DataSubmitMapper;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.stereotype.Service;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Loads the current user's bound submit and returns sanitized judge results.
 */
@Slf4j
@Service
@RequiredArgsConstructor
public class SubmitJudgeQueryService {

    static final String NO_SUBMIT = "No submission is bound to this conversation.";
    static final String NOT_FOUND = "Submission not found.";
    static final String NOT_OWNER = "Submission does not belong to the current user.";
    static final String PROBLEM_MISMATCH = "Submission does not match the current problem.";
    static final String NOT_FINISHED = "Judging is not finished yet.";
    static final String NO_CASES = "Case results are not available yet.";

    private final DataSubmitMapper dataSubmitMapper;
    private final DataJudgeCaseMapper dataJudgeCaseMapper;

    /**
     * Returns the submitId if it belongs to the user and current problem; otherwise blank.
     */
    @DS("master")
    public String bindOwnedSubmitId(String submitId, String userId, String problemId) {
        if (StrUtil.isBlank(submitId)) {
            return "";
        }
        DataSubmit submit = dataSubmitMapper.selectById(submitId);
        String denied = denyReason(submit, userId, problemId);
        if (denied != null) {
            log.warn("忽略非法 submitId={} userId={} problemId={} reason={}",
                    submitId, userId, problemId, denied);
            return "";
        }
        return submitId;
    }

    @DS("master")
    public String getSubmitJudgeSummary(String submitId, String userId, String problemId) {
        LoadedSubmit loaded = loadOwnedFinished(submitId, userId, problemId);
        if (loaded.error != null) {
            return loaded.error;
        }
        return JSONUtil.toJsonPrettyStr(SubmitJudgeSanitizer.summary(loaded.submit, loaded.cases));
    }

    @DS("master")
    public String getSubmitCaseResults(String submitId, String userId, String problemId) {
        LoadedSubmit loaded = loadOwnedFinished(submitId, userId, problemId);
        if (loaded.error != null) {
            return loaded.error;
        }
        if (loaded.cases.isEmpty()) {
            return NO_CASES;
        }
        Map<String, Object> payload = new LinkedHashMap<>();
        payload.put("submitId", loaded.submit.getId());
        payload.put("status", loaded.submit.getStatus());
        payload.put("cases", SubmitJudgeSanitizer.cases(loaded.cases));
        return JSONUtil.toJsonPrettyStr(payload);
    }

    private LoadedSubmit loadOwnedFinished(String submitId, String userId, String problemId) {
        if (StrUtil.isBlank(submitId) || StrUtil.isBlank(userId)) {
            return LoadedSubmit.error(NO_SUBMIT);
        }
        DataSubmit submit = dataSubmitMapper.selectById(submitId);
        String denied = denyReason(submit, userId, problemId);
        if (denied != null) {
            return LoadedSubmit.error(denied);
        }
        if (!Boolean.TRUE.equals(submit.getIsFinish())) {
            return LoadedSubmit.error(NOT_FINISHED);
        }
        List<DataJudgeCase> cases = dataJudgeCaseMapper.selectList(new LambdaQueryWrapper<DataJudgeCase>()
                .eq(DataJudgeCase::getSubmitId, submitId)
                .orderByAsc(DataJudgeCase::getCaseSign));
        return LoadedSubmit.ok(submit, cases == null ? List.of() : cases);
    }

    private static String denyReason(DataSubmit submit, String userId, String problemId) {
        if (submit == null) {
            return NOT_FOUND;
        }
        if (StrUtil.isBlank(userId) || !userId.equals(submit.getUserId())) {
            return NOT_OWNER;
        }
        if (StrUtil.isNotBlank(problemId) && !problemId.equals(submit.getProblemId())) {
            return PROBLEM_MISMATCH;
        }
        return null;
    }

    private static final class LoadedSubmit {
        private final DataSubmit submit;
        private final List<DataJudgeCase> cases;
        private final String error;

        private LoadedSubmit(DataSubmit submit, List<DataJudgeCase> cases, String error) {
            this.submit = submit;
            this.cases = cases;
            this.error = error;
        }

        private static LoadedSubmit ok(DataSubmit submit, List<DataJudgeCase> cases) {
            return new LoadedSubmit(submit, cases, null);
        }

        private static LoadedSubmit error(String error) {
            return new LoadedSubmit(null, List.of(), error);
        }
    }
}
