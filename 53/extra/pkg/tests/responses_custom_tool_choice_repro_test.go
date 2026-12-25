package tests

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/llm-d/llm-d-inference-sim/pkg/common"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Expected statuses are those of vLLM's Responses check_tool_usage at 5e2296e447.
var _ = Describe("REPRO Responses custom tool_choice", func() {
	const (
		functionTool = `"tools":[{"type":"function","name":"get_weather","parameters":{"type":"object","properties":{}}}]`
		customTool   = `"tools":[{"type":"custom","name":"my_custom"}]`
		notFound     = "Tool choice 'function' not found in 'tools' parameter."
	)

	Context("generation", forEachEngine(func() {
		DescribeTable("answers like vLLM",
			func(fields string, wantStatus int, wantMsg string) {
				client, err := startServer(context.TODO(), common.ModeRandom)
				Expect(err).NotTo(HaveOccurred())

				reqBody := fmt.Sprintf(`{"model":%q,"input":%q,%s}`, common.TestModelName, testUserMessage, fields)
				resp, err := client.Post("http://localhost/v1/responses", "application/json", strings.NewReader(reqBody))
				Expect(err).NotTo(HaveOccurred())
				defer func() { Expect(resp.Body.Close()).To(Succeed()) }()

				body, err := io.ReadAll(resp.Body)
				Expect(err).NotTo(HaveOccurred())
				Expect(resp.StatusCode).To(Equal(wantStatus), string(body))
				Expect(string(body)).To(ContainSubstring(wantMsg))
			},
			Entry("unknown custom name, with tools",
				functionTool+`,"tool_choice":{"type":"custom","name":"x"}`, http.StatusBadRequest, notFound),
			Entry("unknown custom name, without tools",
				`"tool_choice":{"type":"custom","name":"x"}`, http.StatusBadRequest, notFound),
			Entry("custom choice naming a declared custom tool",
				customTool+`,"tool_choice":{"type":"custom","name":"my_custom"}`, http.StatusOK, ""),
			Entry("custom choice naming a declared function tool",
				functionTool+`,"tool_choice":{"type":"custom","name":"get_weather"}`, http.StatusOK, ""),
			Entry("control: known function",
				functionTool+`,"tool_choice":{"type":"function","name":"get_weather"}`, http.StatusOK, ""),
			Entry("control: unknown function",
				functionTool+`,"tool_choice":{"type":"function","name":"x"}`, http.StatusBadRequest, notFound),
		)
	}))
})
