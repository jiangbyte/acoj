package io.charlie.web.utils.similarity;

import io.charlie.web.utils.similarity.factory.LanguageStrategy;
import io.charlie.web.utils.similarity.strategy.CLanguageStrategy;
import io.charlie.web.utils.similarity.strategy.CppLanguageStrategy;
import io.charlie.web.utils.similarity.strategy.GoLanguageStrategy;
import io.charlie.web.utils.similarity.strategy.JavaLanguageStrategy;
import io.charlie.web.utils.similarity.strategy.PythonLanguageStrategy;
import org.junit.jupiter.api.Test;

import java.util.List;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

/**
 * Type-1（注释、空白）和 Type-2（再改名、改同类型字面量）的 token 类型序列必须完全一致。
 * GST 打分以 service-similarity/internal/similarity/similarity.go 为准，此处不维护 Java 镜像。
 */
class CloneTypeSimilarityTest {

    @Test
    void pythonType1AndType2ScoreOne() {
        LanguageStrategy strategy = new PythonLanguageStrategy();
        String base = """
                def add(a, b):
                    return a + b
                print(add(1, 2))
                """;
        String type1 = """
                # header

                def add(a, b):  # sum
                    return a + b

                print(add(1, 2))
                """;
        String type2 = """
                def plus(x, y):
                    return x + y
                print(plus(3, 4))
                """;
        String userLeft = """
                # A+B
                x,y = map(int, input().split())
                print(x + y)
                """;
        String userRight = """
                a, b = map(int, input().split())
                print(a+b)
                """;
        assertClone(strategy, "python type-1", base, type1);
        assertClone(strategy, "python type-2", base, type2);
        assertClone(strategy, "python user pair", userLeft, userRight);
    }

    @Test
    void cType1AndType2ScoreOne() {
        LanguageStrategy strategy = new CLanguageStrategy();
        String base = """
                int sum(int numbers[], int length) {
                    int total = 0;
                    for (int i = 0; i < length; i++) {
                        total += numbers[i];
                    }
                    return total;
                }
                """;
        String type1 = """
                /* sum */
                int sum(int numbers[], int length) {
                    int total = 0; // acc

                    for (int i = 0; i < length; i++) {
                            total += numbers[i];
                    }

                    return total;
                }
                """;
        String type2 = """
                int accumulate(int vals[], int n) {
                    int result = 9;
                    for (int idx = 0; idx < n; idx++) {
                        result += vals[idx];
                    }
                    return result;
                }
                """;
        assertClone(strategy, "c type-1", base, type1);
        assertClone(strategy, "c type-2", base, type2);
    }

    @Test
    void cppType1AndType2ScoreOne() {
        LanguageStrategy strategy = new CppLanguageStrategy();
        String base = """
                #include <iostream>
                using namespace std;
                int sumArray(int numbers[], int length) {
                    int total = 0;
                    for (int i = 0; i < length; i++) {
                        total += numbers[i];
                    }
                    return total;
                }
                int main() {
                    int arr[5] = {1, 2, 3, 4, 5};
                    cout << sumArray(arr, 5) << endl;
                    return 0;
                }
                """;
        String type1 = """
                #include <iostream>
                using namespace std;

                // Sum all array elements
                int sumArray(int numbers[], int length) {
                    int total = 0;   // accumulator

                    for (int i = 0; i < length; i++) {
                            total += numbers[i];
                    }

                    return total;
                }

                int main() {
                    /* test data */
                    int arr[5] = {1, 2, 3, 4, 5};

                    cout << sumArray(arr, 5) << endl;
                    return 0;
                }
                """;
        String type2 = """
                #include <iostream>
                using namespace std;
                int accumulateList(int vals[], int n) {
                    int result = 0;
                    for (int idx = 0; idx < n; idx++) {
                        result += vals[idx];
                    }
                    return result;
                }
                int main() {
                    int data[5] = {9, 8, 7, 6, 5};
                    cout << accumulateList(data, 9) << endl;
                    return 0;
                }
                """;
        assertClone(strategy, "cpp type-1", base, type1);
        assertClone(strategy, "cpp type-2", base, type2);
    }

    @Test
    void javaType1AndType2ScoreOne() {
        LanguageStrategy strategy = new JavaLanguageStrategy();
        String base = """
                public class Main {
                    static int sum(int[] numbers, int length) {
                        int total = 0;
                        for (int i = 0; i < length; i++) {
                            total += numbers[i];
                        }
                        return total;
                    }
                }
                """;
        String type1 = """
                public class Main {
                    // sum
                    static int sum(int[] numbers, int length) {
                        int total = 0; /* acc */

                        for (int i = 0; i < length; i++) {
                                total += numbers[i];
                        }

                        return total;
                    }
                }
                """;
        String type2 = """
                public class Program {
                    static int accumulate(int[] vals, int n) {
                        int result = 9;
                        for (int idx = 0; idx < n; idx++) {
                            result += vals[idx];
                        }
                        return result;
                    }
                }
                """;
        assertClone(strategy, "java type-1", base, type1);
        assertClone(strategy, "java type-2", base, type2);
    }

    @Test
    void goType1AndType2ScoreOne() {
        LanguageStrategy strategy = new GoLanguageStrategy();
        String base = """
                package main
                func sum(numbers []int, length int) int {
                    total := 0
                    for i := 0; i < length; i++ {
                        total += numbers[i]
                    }
                    return total
                }
                """;
        String type1 = """
                package main

                // sum
                func sum(numbers []int, length int) int {
                    total := 0 // acc

                    for i := 0; i < length; i++ {
                            total += numbers[i]
                    }

                    return total
                }
                """;
        String type2 = """
                package main
                func accumulate(vals []int, n int) int {
                    result := 9
                    for idx := 0; idx < n; idx++ {
                        result += vals[idx]
                    }
                    return result
                }
                """;
        assertClone(strategy, "go type-1", base, type1);
        assertClone(strategy, "go type-2", base, type2);
    }

    @Test
    void hashCollisionDoesNotMixTokens() {
        LanguageStrategy strategy = new CppLanguageStrategy();
        String left = "Aa";
        String right = "BB";
        assertEquals(left.hashCode(), right.hashCode(), "fixture must collide under String.hashCode");
        List<Integer> leftTokens = strategy.getTokenInfo(left);
        List<Integer> rightTokens = strategy.getTokenInfo(right);
        List<String> leftTexts = strategy.getTokenTexts(leftTokens, left);
        List<String> rightTexts = strategy.getTokenTexts(rightTokens, right);
        assertFalse(leftTokens.isEmpty());
        assertFalse(rightTokens.isEmpty());
        assertEquals(List.of("Aa"), leftTexts);
        assertEquals(List.of("BB"), rightTexts, "hash collision must not reuse another source file's tokens");
        assertEquals(leftTexts, strategy.getTokenTexts(strategy.getTokenInfo(left), left),
                "same source must stay stable after the colliding lookup");
    }

    @Test
    void literalZeroIsKeptAndTextsAlign() {
        LanguageStrategy strategy = new CppLanguageStrategy();
        String code = "int total = 0;\n";
        List<Integer> tokens = strategy.getTokenInfo(code);
        List<String> texts = strategy.getTokenTexts(tokens, code);
        List<String> names = strategy.getTokenNames(tokens);
        assertFalse(tokens.isEmpty());
        assertEquals(tokens.size(), texts.size(), () -> "texts must align with types: names=" + names + " texts=" + texts);
        assertTrue(texts.contains("0"), () -> "literal 0 must stay in token texts: " + texts);
    }

    private void assertClone(LanguageStrategy strategy, String label, String left, String right) {
        // 1. 只校验分词骨架；GST 由 Go 包负责，避免 Java 副本漂移
        List<Integer> leftTokens = strategy.getTokenInfo(left);
        List<Integer> rightTokens = strategy.getTokenInfo(right);
        List<String> leftNames = strategy.getTokenNames(leftTokens);
        List<String> rightNames = strategy.getTokenNames(rightTokens);
        assertFalse(leftTokens.isEmpty(), label + " produced no tokens");
        assertEquals(rightTokens, leftTokens, () -> label + " tokens differ"
                + "\nleft=" + leftNames + "\nright=" + rightNames);
        assertEquals(leftTokens.size(), strategy.getTokenTexts(leftTokens, left).size(), label + " left texts mismatch");
        assertEquals(rightTokens.size(), strategy.getTokenTexts(rightTokens, right).size(), label + " right texts mismatch");
    }
}
