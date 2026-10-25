// Topic and Post CRUD pages for NexForum
package forum

import React from "react";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Link, useNavigate, useParams } from "react-router-dom";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";
import { Separator } from "@/components/ui/separator";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Loader2, MessageSquare, Eye, Clock, MoreHorizontal } from "lucide-react";
import { apiClient } from "@/lib/api/client";
import { useToast } from "@/hooks/use-toast";
import type { TranslationFunction } from "@/lib/i18n";

// Topic List Page
export function TopicsListPage() {
  const [t] = useTranslation();
  const navigate = useNavigate();
  const { toast } = useToast();
  
  const [topics, setTopics] = useState([]);
  const [isLoading, setIsLoading] = useState(true);
  
  React.useEffect(() => {
    loadTopics();
  }, []);
  
  async function loadTopics() {
    try {
      setIsLoading(true);
      const response = await apiClient.get("/topics");
      setTopics(response.data.data || []);
    } catch (err) {
      toast({
        title: t("errors.error"),
        description: t("errors.fetch_failed"),
        variant: "destructive",
      });
    } finally {
      setIsLoading(false);
    }
  }
  
  return (
    <div className="container mx-auto p-4 space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-3xl font-bold">{t("forum.topics")}</h1>
        <Button onClick={() => navigate("/topics/new")}>
          {t("forum.create_topic")}
        </Button>
      </div>
      
      <Tabs defaultValue="latest">
        <TabsList>
          <TabsTrigger value="latest">{t("forum.latest")}</TabsTrigger>
          <TabsTrigger value="popular">{t("forum.popular")}</TabsTrigger>
        </TabsList>
        
        <TabsContent value="latest">
          {isLoading ? (
            <div className="flex justify-center p-8">
              <Loader2 className="animate-spin h-8 w-8" />
            </div>
          ) : topics.length === 0 ? (
            <Card>
              <CardContent className="p-8 text-center text-muted-foreground">
                {t("forum.no_topics_yet")}
              </CardContent>
            </Card>
          ) : (
            <div className="space-y-4">
              {topics.map((topic) => (
                <TopicCard key={topic.id} topic={topic} />
              ))}
            </div>
          )}
        </TabsContent>
      </Tabs>
    </div>
  );
}

function TopicCard({ topic }) {
  const [t] = useTranslation();
  const navigate = useNavigate();
  
  const handleView = () => {
    navigate(`/topics/${topic.id}`);
  };
  
  return (
    <Card className="hover:shadow-md transition-shadow cursor-pointer" onClick={handleView}>
      <CardContent className="p-4">
        <div className="flex items-start gap-4">
          <Avatar className="h-10 w-10">
            <AvatarImage src={topic.author?.avatar_url} />
            <AvatarFallback>{topic.author?.nickname?.charAt(0)}</AvatarFallback>
          </Avatar>
          
          <div className="flex-1 min-w-0">
            <h3 className="font-semibold text-lg mb-1 truncate">
              {typeof topic.title === 'string' ? topic.title : topic.title[Object.keys(topic.title)[0]]}
            </h3>
            
            <div className="flex items-center gap-2 text-sm text-muted-foreground mb-2">
              <span>{topic.author?.nickname}</span>
              <span>•</span>
              <span className="flex items-center gap-1">
                <Clock className="h-3 w-3" />
                {formatRelativeTime(topic.created_at)}
              </span>
            </div>
            
            <div className="flex items-center gap-2">
              {topic.tags?.map((tag) => (
                <Badge key={tag.id} variant="secondary">{tag.name}</Badge>
              ))}
              
              {topic.is_pinned && (
                <Badge variant="outline">{t("forum.pinned")}</Badge>
              )}
            </div>
            
            <div className="flex items-center gap-4 mt-3 text-sm text-muted-foreground">
              <span className="flex items-center gap-1">
                <MessageSquare className="h-4 w-4" />
                {topic.reply_count} {t("forum.replies")}
              </span>
              <span className="flex items-center gap-1">
                <Eye className="h-4 w-4" />
                {topic.view_count} {t("forum.views")}
              </span>
            </div>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}

// Create Topic Page
const createTopicSchema = z.object({
  title: z.string().min(1, "Title is required").max(200, "Title too long"),
  content: z.string().min(1, "Content is required").max(50000, "Content too long"),
  category_id: z.string().min(1, "Category is required"),
  tags: z.array(z.string()).default([]),
});

type CreateTopicFormData = z.infer<typeof createTopicSchema>;

export function CreateTopicPage() {
  const [t] = useTranslation();
  const navigate = useNavigate();
  const { toast } = useToast();
  
  const [categories, setCategories] = useState([]);
  const [isLoading, setIsLoading] = useState(false);
  
  const { register, handleSubmit, formState: { errors }, setValue } = useForm<CreateTopicFormData>({
    resolver: zodResolver(createTopicSchema),
  });
  
  React.useEffect(() => {
    loadCategories();
  }, []);
  
  async function loadCategories() {
    try {
      const response = await apiClient.get("/categories");
      setCategories(response.data.data || []);
    } catch (err) {
      console.error("Failed to load categories:", err);
    }
  }
  
  async function onSubmit(data: CreateTopicFormData) {
    setIsLoading(true);
    
    try {
      await apiClient.post("/topics", data);
      
      toast({
        title: t("forum.topic_created"),
        description: t("forum.topic_created_successfully"),
      });
      
      navigate("/topics");
    } catch (err: any) {
      toast({
        title: t("errors.error"),
        description: err.response?.data?.error?.message || t("errors.create_failed"),
        variant: "destructive",
      });
    } finally {
      setIsLoading(false);
    }
  }
  
  return (
    <div className="container mx-auto p-4 max-w-3xl">
      <h1 className="text-3xl font-bold mb-6">{t("forum.create_topic")}</h1>
      
      <Card>
        <form onSubmit={handleSubmit(onSubmit)}>
          <CardContent className="space-y-4 pt-6">
            <div className="space-y-2">
              <label className="text-sm font-medium">{t("forum.title")}</label>
              <Input 
                {...register("title")}
                placeholder="Enter topic title..."
                disabled={isLoading}
              />
              {errors.title && (
                <p className="text-sm text-red-500">{errors.title.message}</p>
              )}
            </div>
            
            <div className="space-y-2">
              <label className="text-sm font-medium">{t("forum.category")}</label>
              <select 
                {...register("category_id")}
                className="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-primary"
                disabled={isLoading}
              >
                <option value="">Select category...</option>
                {categories.map((cat) => (
                  <option key={cat.id} value={cat.id}>
                    {typeof cat.name === 'string' ? cat.name : cat.name.en || cat.name[Object.keys(cat.name)[0]]}
                  </option>
                ))}
              </select>
              {errors.category_id && (
                <p className="text-sm text-red-500">{errors.category_id.message}</p>
              )}
            </div>
            
            <div className="space-y-2">
              <label className="text-sm font-medium">{t("forum.content")}</label>
              <Textarea 
                {...register("content")}
                placeholder="What would you like to discuss?"
                className="min-h-[300px]"
                disabled={isLoading}
              />
              {errors.content && (
                <p className="text-sm text-red-500">{errors.content.message}</p>
              )}
            </div>
            
            <div className="flex gap-2 pt-4">
              <Button type="submit" disabled={isLoading}>
                {isLoading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                {t("forum.publish")}
              </Button>
              
              <Button type="button" variant="outline" onClick={() => navigate("/topics")}>
                {t("common.cancel")}
              </Button>
            </div>
          </CardContent>
        </form>
      </Card>
    </div>
  );
}

// Helper functions
function formatRelativeTime(dateString: string): string {
  const date = new Date(dateString);
  const now = new Date();
  const diffMs = now.getTime() - date.getTime();
  const diffMins = Math.floor(diffMs / 60000);
  const diffHours = Math.floor(diffMins / 60);
  const diffDays = Math.floor(diffHours / 24);
  
  if (diffMins < 1) return "Just now";
  if (diffMins < 60) return `${diffMins}m ago`;
  if (diffHours < 24) return `${diffHours}h ago`;
  if (diffDays < 7) return `${diffDays}d ago`;
  
  return date.toLocaleDateString();
}
