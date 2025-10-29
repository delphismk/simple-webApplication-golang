package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
)

type Response struct {
	Message string `json:"message"`
}

func rootHandler(w http.ResponseWriter, r *http.Request) {

	// root.htmlを読み込む
	t, err := template.ParseFiles("root.html")

	// テンプレートのパースに失敗した場合
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	//　読み込んだ結果を返却
	t.Execute(w, nil)
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	// JSONを作成
	res := Response{Message: "Hello, Go Web"}
	v, err := json.Marshal(res)

	// JSONのエンコードに失敗した場合
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Println(string(v))

	// header設定
	w.Header().Set("Content-Type", "application/json")

	// ステータスコードを設定
	w.WriteHeader(http.StatusOK)

	// レスポンスボディにJSONを設定
	w.Write(v)
}

func main() {
	// /へのリクエストに対するハンドラ
	http.HandleFunc("/", rootHandler)

	// /helloへのリクエストに対するハンドラ
	http.HandleFunc("/hello/", helloHandler)

	// /へのリクエストに対するハンドラ
	http.ListenAndServe(":8080", nil)

}
