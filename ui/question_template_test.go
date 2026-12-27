/*
 * Licensed to the Apache Software Foundation (ASF) under one
 * or more contributor license agreements.  See the NOTICE file
 * distributed with this work for additional information
 * regarding copyright ownership.  The ASF licenses this file
 * to you under the Apache License, Version 2.0 (the
 * "License"); you may not use this file except in compliance
 * with the License.  You may obtain a copy of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
 * KIND, either express or implied.  See the License for the
 * specific language governing permissions and limitations
 * under the License.
 */

package ui

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
)

func TestQuestionListAvatar(t *testing.T) {
	stub := func(...any) string { return "" }
	tmpl := template.New("question.html").Funcs(template.FuncMap{
		"translator": stub, "timeFormatISO": stub, "translatorTimeFormat": stub,
		"translatorTimeFormatLongDate": stub, "urlTitle": stub,
	})
	for _, name := range []string{"header", "footer", "sort-btns", "page", "hot-question"} {
		template.Must(tmpl.New(name).Parse(""))
	}
	template.Must(tmpl.ParseFS(Template, "template/question.html"))
	for _, avatar := range []string{"https://example.org/uploads/avatar/photo.jpg", "https://www.gravatar.com/avatar/abc"} {
		var b bytes.Buffer
		operator := map[string]string{"Avatar": avatar, "Username": "alice", "DisplayName": "Alice"}
		err := tmpl.Execute(&b, map[string]any{
			"baseURL": "/qa", "data": []map[string]any{{"Operator": operator}},
		})
		if err != nil {
			t.Fatal(err)
		}
		html := b.String()
		if !strings.Contains(html, "src=\""+avatar+"\"") || !strings.Contains(html, "alt=\"\"") {
			t.Errorf("expected a decorative avatar with the original URL %q", avatar)
		}
		if !strings.Contains(html, "href=\"/qa/users/alice\"") || !strings.Contains(html, ">Alice</span>") {
			t.Error("missing profile link or display name")
		}
	}
}
