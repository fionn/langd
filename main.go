package main

import (
	"bufio"
	"encoding/json"
	"io"
	"log"
	"os"

	"github.com/fionn/langd/analysis"
	"github.com/fionn/langd/lsp"
	"github.com/fionn/langd/rpc"
)

// Redo, log to stderr instead?
func getLogger(filename string) *log.Logger {
	logFile, err := os.OpenFile(filename, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if err != nil {
		panic(err)
	}

	return log.New(logFile, "[langd]", log.Ldate|log.Ltime|log.Lshortfile)
}

func main() {
	logger := getLogger("/tmp/log.txt")
	logger.Println("started")

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(rpc.Split)

	state := analysis.NewState()
	writer := os.Stdout

	for scanner.Scan() {
		msg := scanner.Bytes()
		method, content, err := rpc.DecodeMessage(msg)
		if err != nil {
			logger.Printf("Got error: %s", err)
		}
		handleMessage(logger, writer, state, method, content)
	}
}

func handleMessage(logger *log.Logger, writer io.Writer, state analysis.State, method string, contents []byte) {
	logger.Printf("Received msg with method %s", method)

	switch method {
	case "initialize":
		var request lsp.InitializeRequest
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Printf("can't parse: %s", err)
		}
		logger.Printf("Connected to %s %s",
			request.Params.ClientInfo.Name, request.Params.ClientInfo.Version)

		msg := lsp.NewInitializeResponse(request.ID)
		if err := writeResponse(writer, msg); err != nil {
			logger.Printf("error responding")
		}
		logger.Print("sent the reply")
	case "textDocument/didOpen":
		var request lsp.DidOpenTextDocumentNotification
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Printf("textDocument/didOpen: %s", err)
			return
		}
		logger.Printf("Opened %s", request.Params.TextDocument.URI)
		state.OpenDocument(request.Params.TextDocument.URI, request.Params.TextDocument.Text)
	case "textDocument/didChange":
		var request lsp.TextDocumentDidChangeNotification
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Printf("textDocument/didChange: %s", err)
			return
		}
		logger.Printf("Changed %s", request.Params.TextDocument.URI)
		for _, change := range request.Params.ContentChanges {
			diagnostics := state.UpdateDocument(request.Params.TextDocument.URI, change.Text)
			if err := writeResponse(writer, lsp.PublishDiagnosticsNotifications{
				Notification: lsp.Notification{
					RPC:    "2.0",
					Method: "textDocument/publishDiagnostics",
				},
				Params: lsp.PublishDiagnosticsParams{
					URI:         request.Params.TextDocument.URI,
					Diagnostics: diagnostics,
				},
			}); err != nil {
				logger.Printf("Error publishing diagnostics")
			}
		}
	case "textDocument/hover":
		var request lsp.HoverRequest
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Printf("textDocument/hover: %s", err)
			return
		}
		response := state.Hover(request.ID, request.Params.TextDocument.URI, request.Params.Position)
		if err := writeResponse(writer, response); err != nil {
			logger.Printf("Error writing hover response")
		}
		logger.Printf("sent reply")
	case "textDocument/definition":
		var request lsp.DefinitionRequest
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Printf("textDocument/definition: %s", err)
			return
		}
		response := state.Definition(request.ID, request.Params.TextDocument.URI, request.Params.Position)
		if err := writeResponse(writer, response); err != nil {
			logger.Printf("Error writing hover response")
		}
		logger.Printf("sent reply")
	case "textDocument/codeAction":
		var request lsp.CodeActionRequest
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Printf("textDocument/codeAction: %s", err)
			return
		}
		response := state.TextDocumentCodeAction(request.ID, request.Params.TextDocument.URI)
		if err := writeResponse(writer, response); err != nil {
			logger.Printf("Error writing codeAction response")
		}
		logger.Printf("sent reply")
	case "textDocument/completion":
		var request lsp.CompletionRequest
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Printf("textDocument/completion: %s", err)
			return
		}
		response := state.TextDocumentCompletion(request.ID, request.Params.TextDocument.URI)
		if err := writeResponse(writer, response); err != nil {
			logger.Printf("Error writing completion response")
		}
		logger.Printf("sent reply")
	}
}

func writeResponse(writer io.Writer, msg any) error {
	reply := rpc.EncodeMessage(msg)
	_, err := writer.Write([]byte(reply))
	return err
}
