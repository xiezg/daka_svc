package bigfile

import (
	"daka/cfg"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/emicklei/go-restful"
	"google.golang.org/protobuf/proto"
	timestamppb "google.golang.org/protobuf/types/known/timestamppb"
)

func SaveBigFileMetaInfo(s *BigFile) {

	// 创建一个信号通道
	sigs := make(chan os.Signal, 1)
	// 将 SIGINT (CTRL+C) 信号发送到通道
	signal.Notify(sigs, syscall.SIGINT)

	// 等待信号
	<-sigs

	if data, err := proto.Marshal(s); err == nil {
		os.WriteFile(cfg.IndexFilePath, data, 0644)
	}

	os.Exit(0)
}

type BigFileServer struct {
	container *restful.Container
	bigFile   *BigFile //一个大文件，内部存储所有的小文件
}

func NewBigFileServer() *BigFileServer {

	bigFile := &BigFile{}

	if data, err := os.ReadFile(cfg.IndexFilePath); err == nil {
		if err := proto.Unmarshal(data, bigFile); err != nil {
			panic(err)
		}
	} else if !os.IsNotExist(err) {
		panic(err)
	}

	go SaveBigFileMetaInfo(bigFile)

	return &BigFileServer{
		container: restful.NewContainer(),
		bigFile:   bigFile,
	}
}

func (s *BigFileServer) writeFileToSmallFile(src multipart.File, dst *SmallFile) error {

	f, err := os.OpenFile(cfg.DataFilePath, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return err
	}

	defer f.Close()

	if rst, err := f.Seek(dst.Offset, 0); err != nil || rst != dst.Offset {
		return fmt.Errorf("Seek fails. %v %v", rst, err)
	}

	if _, err := io.Copy(f, src); err != nil {
		return err
	}

	return nil
}

// 在big文件中查找一个空位置在存在文件
func (s *BigFileServer) findEmptySmallFile(fileSize int64) *SmallFile {

	var offset int64 = 0

	//优先找空位置
	for _, item := range s.bigFile.List {
		offset = item.Offset + item.Size

		if !item.Del { //文件被占用
			continue
		}

		if item.Size < fileSize { //文件已被删除，但是空间不够
			continue
		}

		//没有考虑这个空闲位置的空间与预存文件的大小的匹配度，可能会导致浪费空间。
		return item
	}

	item := new(SmallFile)
	item.Size = fileSize
	item.Offset = offset
	item.CreateTime = timestamppb.Now()

	s.bigFile.List = append(s.bigFile.List, item)

	return item
}

func (s *BigFileServer) installHandler() {
	ws := new(restful.WebService)
	ws.Path("/daka/api/fs")
	ws.Route(ws.POST("/add").To(s.UploadFile))
	ws.Route(ws.GET("/{fileId}").To(s.DownloadFile))
	ws.Route(ws.DELETE("/{fileId}").To(s.DeleteFile))
	s.container.Add(ws)
}

func (s *BigFileServer) UploadFile(r *restful.Request, w *restful.Response) {
	file, fileHeader, err := r.Request.FormFile("file")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	sf := s.findEmptySmallFile(fileHeader.Size)
	s.writeFileToSmallFile(file, sf)

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("File uploaded successfully!"))
}

func (s *BigFileServer) DownloadFile(r *restful.Request, w *restful.Response) {
}

func (s *BigFileServer) DeleteFile(r *restful.Request, w *restful.Response) {
}

func (s *BigFileServer) Start() {
	s.installHandler()

	hs := &http.Server{
		Addr:    fmt.Sprintf(":%d", 8002),
		Handler: s.container,
	}

	hs.ListenAndServe()
}
