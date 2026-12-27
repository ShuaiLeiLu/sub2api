package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSolveCandyDrawer(t *testing.T) {
	// Classic puzzle: (7,9,8) circle, (7,6,4) star -> exact worst-case minimum is 21
	require.Equal(t, 21, solveCandyDrawer(7, 9, 8, 7, 6, 4))
	// Symmetric small check: (1,1,1) and (1,1,1) -> x>=2, y>=2, (x>=3||y>=3) -> min 5
	require.Equal(t, 5, solveCandyDrawer(1, 1, 1, 1, 1, 1))
}

func TestSolveBridgeTorch(t *testing.T) {
	require.Equal(t, 17, solveBridgeTorch(1, 2, 5, 10))
	// When b is large relative to a, shuttle strategy 2a+b+c+d wins
	require.Equal(t, 21, solveBridgeTorch(1, 6, 6, 7))
}

func TestSolveBooksDerangement5(t *testing.T) {
	require.Equal(t, 12, solveBooksDerangement5(1, 5))
	// Reversing (5 before 1) must sum with (1 before 5) to total derangements D_5 = 44
	require.Equal(t, 44, solveBooksDerangement5(1, 5)+solveBooksDerangement5(5, 1))
}

func TestExtractIntegerAnswer(t *testing.T) {
	require.Equal(t, "21", extractIntegerAnswer("推理过程...\n答案：21"))
	require.Equal(t, "17", extractIntegerAnswer("Step 1...\nAnswer: 17\n"))
	require.Equal(t, "12", extractIntegerAnswer("最终结果为：\n12"))
	require.Equal(t, "", extractIntegerAnswer("这里没有任何数字答案"))
}

func TestGradeLiveIQResult_SandboxAndCiallo(t *testing.T) {
	svc := &GroupMonitorService{}

	cialloInst, err := svc.BuildIQTestInstance(IQQuestionCialloProbe, false)
	require.NoError(t, err)
	resOK := &IQTestRunResult{Reply: iqCialloTarget}
	gradeLiveIQResult(resOK, cialloInst)
	require.Equal(t, "correct", resOK.Verdict)

	sandboxInst, err := svc.BuildIQTestInstance(IQQuestionNeonSandbox, false)
	require.NoError(t, err)
	resHTML := &IQTestRunResult{
		Reply: "```html\n<!DOCTYPE html><html><body><canvas id=\"c\"></canvas><script>window.addEventListener('click',()=>{})</script></body></html>\n```",
	}
	gradeLiveIQResult(resHTML, sandboxInst)
	require.Equal(t, "correct", resHTML.Verdict)
	require.Contains(t, resHTML.SandboxHTML, "<canvas")
}
