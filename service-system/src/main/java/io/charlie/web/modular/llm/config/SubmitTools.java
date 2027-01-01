package io.charlie.web.modular.llm.config;

import cn.hutool.core.util.StrUtil;
import io.charlie.web.modular.llm.submit.SubmitJudgeQueryService;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.ai.chat.model.ToolContext;
import org.springframework.ai.tool.annotation.Tool;
import org.springframework.stereotype.Component;

import java.util.Map;

/**
 * Read-only tools for the current conversation's bound submit.
 * Submit IDs come from ToolContext, never from the model.
 */
@Slf4j
@Component
@RequiredArgsConstructor
public class SubmitTools {

    private final SubmitJudgeQueryService submitJudgeQueryService;
    private final LlmToolTraceRecorder toolTraceRecorder;

    @Tool(description = "Get the current user's bound submission summary: overall status, score, time, memory, language, and whether judging finished. Uses the conversation submitId; do not ask the user for a submit ID.")
    public String getSubmitJudgeSummary(ToolContext toolContext) {
        BoundSubmit bound = BoundSubmit.from(toolContext);
        return toolTraceRecorder.trace("getSubmitJudgeSummary", Map.of("submitId", bound.submitId), toolContext,
                () -> submitJudgeQueryService.getSubmitJudgeSummary(bound.submitId, bound.userId, bound.problemId));
    }

    @Tool(description = "Get sanitized per-case judge results for the current user's bound submission. Hidden cases only include status, time, memory, and score. Sample cases may include the user's output and the public sample expected output. Hidden inputs and hidden answers are never returned.")
    public String getSubmitCaseResults(ToolContext toolContext) {
        BoundSubmit bound = BoundSubmit.from(toolContext);
        return toolTraceRecorder.trace("getSubmitCaseResults", Map.of("submitId", bound.submitId), toolContext,
                () -> submitJudgeQueryService.getSubmitCaseResults(bound.submitId, bound.userId, bound.problemId));
    }

    private static final class BoundSubmit {
        private final String submitId;
        private final String userId;
        private final String problemId;

        private BoundSubmit(String submitId, String userId, String problemId) {
            this.submitId = submitId;
            this.userId = userId;
            this.problemId = problemId;
        }

        private static BoundSubmit from(ToolContext toolContext) {
            String submitId = "";
            String userId = "";
            String problemId = "";
            if (toolContext != null && toolContext.getContext() != null) {
                Map<String, Object> map = toolContext.getContext();
                submitId = asStr(map.get("submitId"));
                userId = asStr(map.get("userId"));
                problemId = asStr(map.get("problemId"));
            }
            if (StrUtil.isBlank(submitId) || StrUtil.isBlank(userId)) {
                LlmToolTraceContext.Holder holder = LlmToolTraceContext.get();
                if (holder != null) {
                    if (StrUtil.isBlank(submitId)) {
                        submitId = StrUtil.nullToEmpty(holder.submitId);
                    }
                    if (StrUtil.isBlank(userId)) {
                        userId = StrUtil.nullToEmpty(holder.userId);
                    }
                    if (StrUtil.isBlank(problemId)) {
                        problemId = StrUtil.nullToEmpty(holder.problemId);
                    }
                }
            }
            return new BoundSubmit(submitId, userId, problemId);
        }

        private static String asStr(Object value) {
            return value == null ? "" : String.valueOf(value);
        }
    }
}
