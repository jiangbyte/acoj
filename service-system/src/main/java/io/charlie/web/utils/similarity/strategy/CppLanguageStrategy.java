package io.charlie.web.utils.similarity.strategy;

import io.charlie.web.utils.similarity.factory.LanguageStrategy;
import io.charlie.web.utils.similarity.language.cpp.CPP14Lexer;
import io.charlie.web.utils.similarity.language.cpp.CPP14Parser;
import io.charlie.web.utils.similarity.utils.TokenParseSupport;
import io.charlie.web.utils.similarity.utils.TokenParseSupport.ParsedTokens;
import lombok.extern.slf4j.Slf4j;
import org.antlr.v4.runtime.CharStreams;
import org.antlr.v4.runtime.CommonTokenStream;
import org.antlr.v4.runtime.Vocabulary;
import org.antlr.v4.runtime.atn.PredictionMode;
import org.springframework.stereotype.Component;

import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.ConcurrentMap;

@Slf4j
@Component("cppLanguageStrategy")
public class CppLanguageStrategy implements LanguageStrategy {
    private final Vocabulary vocabulary;
    private final ConcurrentMap<String, ParsedTokens> tokenCache;

    public CppLanguageStrategy() {
        this.vocabulary = CPP14Lexer.VOCABULARY;
        this.tokenCache = TokenParseSupport.newCache();
    }

    @Override
    public List<Integer> getTokenInfo(String code) {
        return TokenParseSupport.copyTypes(load(code));
    }

    @Override
    public List<String> getTokenNames(List<Integer> tokenValues) {
        return TokenParseSupport.tokenNames(vocabulary, tokenValues);
    }

    @Override
    public List<String> getTokenTexts(List<Integer> tokenValues, String code) {
        return TokenParseSupport.copyTexts(load(code), tokenValues, log, "C++");
    }

    private ParsedTokens load(String code) {
        return TokenParseSupport.load(tokenCache, "cpp", code, this::parseTokens);
    }

    private ParsedTokens parseTokens(String code) {
        List<Integer> types = new ArrayList<>();
        List<String> texts = new ArrayList<>();
        try {
            CPP14Lexer lexer = new CPP14Lexer(CharStreams.fromString(code));
            TokenParseSupport.setupErrorListener(lexer, log);
            CommonTokenStream tokens = new CommonTokenStream(lexer);
            CPP14Parser parser = new CPP14Parser(tokens);
            TokenParseSupport.setupErrorListener(parser, log);
            parser.getInterpreter().setPredictionMode(PredictionMode.SLL);

            CPP14Parser.TranslationUnitContext tree;
            try {
                tree = parser.translationUnit();
            } catch (Exception e) {
                parser.reset();
                parser.getInterpreter().setPredictionMode(PredictionMode.LL);
                tree = parser.translationUnit();
            }
            TokenParseSupport.traverse(tree, types, texts);
        } catch (Exception e) {
            log.warn("解析C++代码失败，尝试词法分析: {}", e.getMessage());
            types.clear();
            texts.clear();
            if (!TokenParseSupport.fallbackToLexer(new CPP14Lexer(CharStreams.fromString(code)), log, types, texts)) {
                return ParsedTokens.EMPTY;
            }
        }
        return new ParsedTokens(types, texts);
    }
}
