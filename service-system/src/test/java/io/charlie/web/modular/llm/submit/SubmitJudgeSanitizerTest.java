package io.charlie.web.modular.llm.submit;

import cn.hutool.json.JSONUtil;
import io.charlie.web.modular.data.judgecase.entity.DataJudgeCase;
import org.junit.jupiter.api.Test;

import java.math.BigDecimal;
import java.util.List;
import java.util.Map;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

class SubmitJudgeSanitizerTest {

    @Test
    void hiddenCaseOmitsIoAndAnswers() {
        DataJudgeCase hidden = hiddenCase();
        Map<String, Object> view = SubmitJudgeSanitizer.caseView(hidden);
        String json = JSONUtil.toJsonStr(view);

        assertEquals("case7", view.get("caseSign"));
        assertEquals(false, view.get("isSample"));
        assertEquals("WRONG_ANSWER", view.get("status"));
        assertFalse(view.containsKey("inputData"));
        assertFalse(view.containsKey("outputData"));
        assertFalse(view.containsKey("userOutput"));
        assertFalse(view.containsKey("expectedOutput"));
        assertFalse(view.containsKey("matched"));
        assertFalse(json.contains("HIDDEN_INPUT"));
        assertFalse(json.contains("HIDDEN_USER_OUTPUT"));
        assertFalse(json.contains("HIDDEN_EXPECTED"));
    }

    @Test
    void sampleCaseIncludesUserOutputAndExpectedComparison() {
        DataJudgeCase sample = sampleCase();
        Map<String, Object> view = SubmitJudgeSanitizer.caseView(sample);

        assertEquals(true, view.get("isSample"));
        assertEquals("42\n", view.get("userOutput"));
        assertEquals("42\n", view.get("expectedOutput"));
        assertEquals(true, view.get("matched"));
        assertFalse(view.containsKey("inputData"));
    }

    @Test
    void sampleMismatchIsReported() {
        DataJudgeCase sample = sampleCase();
        sample.setOutputData("0\n");
        Map<String, Object> view = SubmitJudgeSanitizer.caseView(sample);
        assertEquals(false, view.get("matched"));
        assertEquals("0\n", view.get("userOutput"));
        assertEquals("42\n", view.get("expectedOutput"));
    }

    @Test
    void caseListJsonKeepsHiddenSecretsOut() {
        String json = JSONUtil.toJsonStr(SubmitJudgeSanitizer.cases(List.of(sampleCase(), hiddenCase())));
        assertTrue(json.contains("userOutput"));
        assertTrue(json.contains("expectedOutput"));
        assertFalse(json.contains("HIDDEN_INPUT"));
        assertFalse(json.contains("HIDDEN_USER_OUTPUT"));
        assertFalse(json.contains("HIDDEN_EXPECTED"));
    }

    private static DataJudgeCase hiddenCase() {
        DataJudgeCase judgeCase = new DataJudgeCase();
        judgeCase.setCaseSign("case7");
        judgeCase.setIsSample(false);
        judgeCase.setStatus("WRONG_ANSWER");
        judgeCase.setMaxTime(new BigDecimal("12.00"));
        judgeCase.setMaxMemory(new BigDecimal("1024.00"));
        judgeCase.setScore(BigDecimal.ZERO);
        judgeCase.setMessage("Wrong Answer");
        judgeCase.setInputData("HIDDEN_INPUT");
        judgeCase.setOutputData("HIDDEN_USER_OUTPUT");
        judgeCase.setExpectedOutput("HIDDEN_EXPECTED");
        return judgeCase;
    }

    private static DataJudgeCase sampleCase() {
        DataJudgeCase judgeCase = new DataJudgeCase();
        judgeCase.setCaseSign("case1");
        judgeCase.setIsSample(true);
        judgeCase.setStatus("ACCEPTED");
        judgeCase.setMaxTime(new BigDecimal("8.00"));
        judgeCase.setMaxMemory(new BigDecimal("512.00"));
        judgeCase.setScore(new BigDecimal("10.00"));
        judgeCase.setInputData("1 2");
        judgeCase.setOutputData("42\n");
        judgeCase.setExpectedOutput("42\n");
        return judgeCase;
    }
}
