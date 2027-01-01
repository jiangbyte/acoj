package io.charlie.web.modular.llm.submit;

import cn.hutool.core.util.StrUtil;
import io.charlie.web.modular.data.judgecase.entity.DataJudgeCase;
import io.charlie.web.modular.data.submit.entity.DataSubmit;

import java.math.BigDecimal;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Builds LLM-safe submit/case views. Hidden cases never expose I/O or answers.
 */
public final class SubmitJudgeSanitizer {

    static final int TEXT_MAX = 1500;

    private SubmitJudgeSanitizer() {
    }

    public static Map<String, Object> summary(DataSubmit submit, List<DataJudgeCase> cases) {
        Map<String, Object> view = new LinkedHashMap<>();
        view.put("submitId", submit.getId());
        view.put("problemId", submit.getProblemId());
        view.put("language", submit.getLanguage());
        view.put("status", submit.getStatus());
        view.put("score", totalScore(cases));
        view.put("maxTime", submit.getMaxTime());
        view.put("maxMemory", submit.getMaxMemory());
        view.put("isFinish", Boolean.TRUE.equals(submit.getIsFinish()));
        view.put("message", truncate(submit.getMessage()));
        view.put("caseCount", cases == null ? 0 : cases.size());
        return view;
    }

    public static List<Map<String, Object>> cases(List<DataJudgeCase> cases) {
        List<Map<String, Object>> views = new ArrayList<>();
        if (cases == null) {
            return views;
        }
        for (DataJudgeCase judgeCase : cases) {
            views.add(caseView(judgeCase));
        }
        return views;
    }

    public static Map<String, Object> caseView(DataJudgeCase judgeCase) {
        Map<String, Object> view = new LinkedHashMap<>();
        boolean sample = Boolean.TRUE.equals(judgeCase.getIsSample());
        view.put("caseSign", judgeCase.getCaseSign());
        view.put("isSample", sample);
        view.put("status", judgeCase.getStatus());
        view.put("maxTime", judgeCase.getMaxTime());
        view.put("maxMemory", judgeCase.getMaxMemory());
        view.put("score", judgeCase.getScore());
        view.put("message", truncate(judgeCase.getMessage()));
        if (sample) {
            String userOutput = truncate(judgeCase.getOutputData());
            String expectedOutput = truncate(judgeCase.getExpectedOutput());
            view.put("userOutput", userOutput);
            view.put("expectedOutput", expectedOutput);
            view.put("matched", outputsMatch(judgeCase.getOutputData(), judgeCase.getExpectedOutput()));
        }
        return view;
    }

    static boolean outputsMatch(String userOutput, String expectedOutput) {
        return normalize(userOutput).equals(normalize(expectedOutput));
    }

    static String truncate(String value) {
        if (value == null) {
            return null;
        }
        if (value.length() <= TEXT_MAX) {
            return value;
        }
        return value.substring(0, TEXT_MAX) + "...[truncated]";
    }

    private static String normalize(String value) {
        return StrUtil.nullToEmpty(value).stripTrailing();
    }

    private static BigDecimal totalScore(List<DataJudgeCase> cases) {
        BigDecimal total = BigDecimal.ZERO;
        if (cases == null) {
            return total;
        }
        for (DataJudgeCase judgeCase : cases) {
            if (judgeCase.getScore() != null) {
                total = total.add(judgeCase.getScore());
            }
        }
        return total;
    }
}
