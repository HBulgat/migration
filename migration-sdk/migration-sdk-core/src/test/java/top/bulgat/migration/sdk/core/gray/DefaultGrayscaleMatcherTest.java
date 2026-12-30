package top.bulgat.migration.sdk.core.gray;

import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.util.List;
import java.util.Map;
import org.junit.jupiter.api.Test;
import top.bulgat.migration.sdk.core.model.GrayConfig;

class DefaultGrayMatcherTest {

    private final DefaultGrayMatcher matcher = new DefaultGrayMatcher();

    @Test
    void match_shouldHitWhitelist() {
        GrayConfig rule = GrayConfig.builder()
                .ruleType("WHITELIST")
                .ruleValue("[\"1001\",\"1002\"]")
                .enable(true)
                .build();

        assertTrue(matcher.match(List.of(rule), Map.of("userId", "1001")));
        assertFalse(matcher.match(List.of(rule), Map.of("userId", "1003")));
    }

    @Test
    void match_shouldHitPercentageWhenHundred() {
        GrayConfig rule = GrayConfig.builder()
                .ruleType("PERCENTAGE")
                .ruleValue("100")
                .enable(true)
                .build();

        assertTrue(matcher.match(List.of(rule), Map.of("userId", "any-user")));
    }

    @Test
    void match_shouldEvaluateExpression() {
        GrayConfig rule = GrayConfig.builder()
                .ruleType("EXPRESSION")
                .ruleValue("userId == '1001' && level >= `3`")
                .enable(true)
                .build();

        assertTrue(matcher.match(List.of(rule), Map.of("userId", "1001", "level", 3)));
        assertFalse(matcher.match(List.of(rule), Map.of("userId", "1002", "level", 3)));
    }

    @Test
    void match_shouldEvaluateMultipleRulesAndRespectBlacklistVeto() {
        GrayConfig whitelist1 = GrayConfig.builder()
                .ruleType("WHITELIST")
                .ruleValue("[1001]")
                .enable(true)
                .build();
        GrayConfig whitelist2 = GrayConfig.builder()
                .ruleType("WHITELIST")
                .ruleValue("[\"2002\"]")
                .enable(true)
                .build();
        GrayConfig blacklist = GrayConfig.builder()
                .ruleType("BLACKLIST")
                .ruleValue("[1001]")
                .enable(true)
                .build();

        // Numeric JSON array matches string/numeric userId
        assertTrue(matcher.match(List.of(whitelist1, whitelist2), Map.of("userId", "1001")));
        // Second rule is evaluated when first rule misses
        assertTrue(matcher.match(List.of(whitelist1, whitelist2), Map.of("userId", "2002")));
        // Blacklist vetoes whitelist hit
        assertFalse(matcher.match(List.of(whitelist1, blacklist), Map.of("userId", "1001")));
    }

    @Test
    void match_shouldNotOverflowHashOnMinValueSubject() {
        // "polygenelubricants" FNV-1a 32-bit bucket == 87, NOT < 1
        GrayConfig rule = GrayConfig.builder()
                .ruleType("PERCENTAGE")
                .ruleValue("1")
                .enable(true)
                .build();
        assertFalse(matcher.match(List.of(rule), Map.of("userId", "polygenelubricants")));
    }

    @Test
    void match_shouldMatchGoSdkFnv1aBucketsExactly() {
        // "u_vip_1" -> bucket 28; "user-1001" -> bucket 15 (aligned with Go SDK fnv.New32a)
        GrayConfig pct29 = GrayConfig.builder().ruleType("PERCENTAGE").ruleValue("29").enable(true).build();
        GrayConfig pct28 = GrayConfig.builder().ruleType("PERCENTAGE").ruleValue("28").enable(true).build();
        assertTrue(matcher.match(List.of(pct29), Map.of("userId", "u_vip_1")));
        assertFalse(matcher.match(List.of(pct28), Map.of("userId", "u_vip_1")));

        GrayConfig pct16 = GrayConfig.builder().ruleType("PERCENTAGE").ruleValue("16").enable(true).build();
        GrayConfig pct15 = GrayConfig.builder().ruleType("PERCENTAGE").ruleValue("15").enable(true).build();
        assertTrue(matcher.match(List.of(pct16), Map.of("userId", "user-1001")));
        assertFalse(matcher.match(List.of(pct15), Map.of("userId", "user-1001")));
    }

//    @Test
    void match_shouldHitPercentageRandomly() {
        // Create matcher with RANDOM strategy
        DefaultGrayMatcher randomMatcher = new DefaultGrayMatcher();

        GrayConfig rule = GrayConfig.builder()
                .ruleType("PERCENTAGE")
                .ruleValue("50")
                .enable(true)
                .build();

        int hits = 0;
        int total = 1000;
        Map<String, Object> params = Map.of("userId", "stable-id");
        for (int i = 0; i < total; i++) {
            if (randomMatcher.match(List.of(rule), params)) {
                hits++;
            }
        }

        // Probabilistic check for 50%
        assertTrue(hits > 0 && hits < total, "Random strategy should distribute hits. Actual hits: " + hits);
    }
}
